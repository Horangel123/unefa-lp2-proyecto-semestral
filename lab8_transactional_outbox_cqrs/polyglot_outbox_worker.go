package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/gocql/gocql"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	loteMax        = 50
	pollingEspera  = 200 * time.Millisecond
	insertCDR      = `INSERT INTO unefa_telco_5g.cdr_por_abonado_dia
		(msisdn, bucket_fecha, timestamp_evento, id_cdr, tipo_servicio,
		 celda_id, destino, duracion_seg, bytes_subida, bytes_bajada)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	sqlCheckViolation = "23514"
)

// CDREvent es el payload serializado en outbox_events.payload_jsonb.
type CDREvent struct {
	Msisdn          string    `json:"msisdn"`
	TipoServicio    string    `json:"tipo_servicio"`
	CeldaID         string    `json:"celda_id"`
	Destino         string    `json:"destino"`
	DuracionSeg     int       `json:"duracion_seg"`
	BytesSubida     int64     `json:"bytes_subida"`
	BytesBajada     int64     `json:"bytes_bajada"`
	Monto           float64   `json:"monto"` // >0 recarga, <0 consumo
	TimestampEvento time.Time `json:"timestamp_evento"`
}

type outboxRow struct {
	ID      pgtype.UUID
	Payload []byte
}

type stats struct {
	cmdOK, cmdRechazados, cmdError atomic.Int64
	proyectados, falloScylla       atomic.Int64
}

// ---------------------------------------------------------------------------
// FASE 1: Command Side (ACID en PostgreSQL)
// ---------------------------------------------------------------------------
func procesarOperacion(ctx context.Context, pool *pgxpool.Pool, ev CDREvent) error {
	tx, err := pool.Begin(ctx) // tx.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) // no-op si ya hubo Commit

	// 1.a Descontar / acreditar saldo (el CHECK saldo >= 0 protege el invariante).
	tag, err := tx.Exec(ctx,
		`UPDATE abonados_bcnf SET saldo = saldo + $1 WHERE msisdn = $2`, ev.Monto, ev.Msisdn)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("abonado %s inexistente", ev.Msisdn)
	}

	tipo, evType := "CONSUMO", "ConsumoRegistrado"
	if ev.Monto > 0 {
		tipo, evType = "RECARGA", "RecargaAplicada"
	}

	// 1.b Registrar la operación.
	if _, err = tx.Exec(ctx,
		`INSERT INTO transacciones_bss (msisdn, tipo, monto) VALUES ($1, $2, $3)`,
		ev.Msisdn, tipo, ev.Monto); err != nil {
		return err
	}

	// 1.c Insertar el evento en la outbox, MISMA transacción.
	payload, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx,
		`INSERT INTO outbox_events (aggregate_id, event_type, payload_jsonb, status)
		 VALUES ($1, $2, $3, 'PENDING')`, ev.Msisdn, evType, payload); err != nil {
		return err
	}

	return tx.Commit(ctx) // único commit atómico
}

// ---------------------------------------------------------------------------
// FASE 2 y 3: Dispatcher (SKIP LOCKED) + proyección idempotente en ScyllaDB
// ---------------------------------------------------------------------------
func proyectarEnScylla(ctx context.Context, s *gocql.Session, id pgtype.UUID, raw []byte) error {
	var ev CDREvent
	if err := json.Unmarshal(raw, &ev); err != nil {
		return fmt.Errorf("payload inválido: %w", err)
	}
	ts := ev.TimestampEvento.UTC()
	bucket := time.Date(ts.Year(), ts.Month(), ts.Day(), 0, 0, 0, 0, time.UTC)

	return s.Query(insertCDR,
		ev.Msisdn, bucket, ts, gocql.UUID(id.Bytes), // id_cdr = event_id (idempotente)
		ev.TipoServicio, ev.CeldaID, ev.Destino,
		ev.DuracionSeg, ev.BytesSubida, ev.BytesBajada).
		Consistency(gocql.LocalQuorum).
		Idempotent(true).
		WithContext(ctx).
		Exec()
}

func procesarLote(ctx context.Context, pool *pgxpool.Pool, s *gocql.Session, st *stats) (int, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	// Los locks de fila se mantienen hasta el Commit; otros workers saltan
	// estas filas (SKIP LOCKED) y toman las siguientes.
	rows, err := tx.Query(ctx, `
		SELECT event_id, payload_jsonb FROM outbox_events
		WHERE status = 'PENDING' ORDER BY created_at
		LIMIT 50 FOR UPDATE SKIP LOCKED`)
	if err != nil {
		return 0, err
	}
	var lote []outboxRow
	for rows.Next() {
		var r outboxRow
		if err := rows.Scan(&r.ID, &r.Payload); err != nil {
			rows.Close()
			return 0, err
		}
		lote = append(lote, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(lote) == 0 {
		return 0, nil
	}

	// Proyección: SOLO los confirmados por Scylla (LOCAL_QUORUM) se marcan.
	for _, r := range lote {
		if err := proyectarEnScylla(ctx, s, r.ID, r.Payload); err != nil {
			st.falloScylla.Add(1)
			log.Printf("[dispatcher] Scylla falló, el evento sigue PENDING: %v", err)
			continue
		}
		if _, err := tx.Exec(ctx,
			`UPDATE outbox_events SET status = 'PROCESSED', processed_at = now()
			 WHERE event_id = $1`, r.ID); err != nil {
			return 0, err
		}
		st.proyectados.Add(1)
	}
	// Si el Commit falla, los eventos quedan PENDING y se reintentan: la
	// proyección es un upsert determinista, así que no hay duplicados.
	return len(lote), tx.Commit(ctx)
}

func dispatcher(ctx context.Context, id int, pool *pgxpool.Pool, s *gocql.Session, st *stats, wg *sync.WaitGroup) {
	defer wg.Done()
	for ctx.Err() == nil {
		n, err := procesarLote(ctx, pool, s, st)
		if err != nil && ctx.Err() == nil {
			log.Printf("[dispatcher %d] error: %v", id, err)
		}
		if n == 0 || err != nil {
			select {
			case <-ctx.Done():
				return
			case <-time.After(pollingEspera):
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Generador de carga (productores del Command Side)
// ---------------------------------------------------------------------------
func productor(ctx context.Context, id int, pool *pgxpool.Pool, cuota int, st *stats, wg *sync.WaitGroup) {
	defer wg.Done()
	rng := rand.New(rand.NewSource(time.Now().UnixNano() + int64(id)*104729))
	servicios := []string{"VOZ", "SMS", "DATOS_5G"}

	for i := 0; i < cuota && ctx.Err() == nil; i++ {
		ev := CDREvent{
			Msisdn:          fmt.Sprintf("58412%07d", rng.Intn(100)),
			CeldaID:         fmt.Sprintf("CELL-%04d", rng.Intn(5000)),
			Destino:         fmt.Sprintf("58414%07d", rng.Intn(10_000_000)),
			DuracionSeg:     rng.Intn(3600),
			BytesSubida:     int64(rng.Intn(1 << 20)),
			BytesBajada:     int64(rng.Intn(1 << 24)),
			TimestampEvento: time.Now().UTC().Truncate(time.Millisecond),
		}
		if rng.Intn(10) < 3 { // 30% recargas
			ev.TipoServicio, ev.Monto = "RECARGA", float64(5+rng.Intn(46))
		} else { // 70% consumos
			ev.TipoServicio = servicios[rng.Intn(len(servicios))]
			ev.Monto = -float64(1+rng.Intn(5)) / 2
		}

		err := procesarOperacion(ctx, pool, ev)
		var pgErr *pgconn.PgError
		switch {
		case err == nil:
			st.cmdOK.Add(1)
		case errors.As(err, &pgErr) && pgErr.Code == sqlCheckViolation:
			st.cmdRechazados.Add(1) // saldo insuficiente: ROLLBACK, sin evento
		default:
			st.cmdError.Add(1)
			log.Printf("[productor %d] error: %v", id, err)
		}
	}
}

func pendientes(ctx context.Context, pool *pgxpool.Pool) (int, error) {
	var n int
	err := pool.QueryRow(ctx, `SELECT count(*) FROM outbox_events WHERE status = 'PENDING'`).Scan(&n)
	return n, err
}

func main() {
	pgDSN := flag.String("pg", "postgres://postgres:postgres@localhost:5432/unefa_bss", "DSN PostgreSQL")
	scyllaHost := flag.String("scylla", "127.0.0.1", "nodo ScyllaDB")
	eventos := flag.Int("eventos", 2000, "operaciones totales a generar")
	productores := flag.Int("productores", 8, "goroutines productoras")
	workers := flag.Int("workers", 4, "goroutines despachadoras")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, *pgDSN)
	if err != nil {
		log.Fatalf("PostgreSQL: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("PostgreSQL ping: %v", err)
	}

	cluster := gocql.NewCluster(*scyllaHost)
	cluster.Keyspace = "unefa_telco_5g"
	cluster.Consistency = gocql.LocalQuorum
	cluster.Timeout = 10 * time.Second
	// Docker: los peers anuncian IPs internas; nos quedamos con el nodo indicado.
	cluster.DisableInitialHostLookup = true
	cluster.IgnorePeerAddr = true
	session, err := cluster.CreateSession()
	if err != nil {
		log.Fatalf("ScyllaDB: %v", err)
	}
	defer session.Close()

	st := &stats{}
	inicio := time.Now()

	// Dispatchers (Fase 2 y 3)
	dctx, cancelDisp := context.WithCancel(ctx)
	var dwg sync.WaitGroup
	for i := 0; i < *workers; i++ {
		dwg.Add(1)
		go dispatcher(dctx, i, pool, session, st, &dwg)
	}

	// Productores (Fase 1)
	var pwg sync.WaitGroup
	cuota := *eventos / *productores
	for i := 0; i < *productores; i++ {
		pwg.Add(1)
		go productor(ctx, i, pool, cuota, st, &pwg)
	}
	pwg.Wait()
	log.Printf("Command Side terminado: %d OK, %d rechazados, %d errores",
		st.cmdOK.Load(), st.cmdRechazados.Load(), st.cmdError.Load())

	// Drenar la outbox antes de apagar los dispatchers.
	deadline := time.Now().Add(60 * time.Second)
	for ctx.Err() == nil && time.Now().Before(deadline) {
		n, err := pendientes(ctx, pool)
		if err == nil && n == 0 {
			break
		}
		time.Sleep(300 * time.Millisecond)
	}
	cancelDisp()
	dwg.Wait()

	pend, _ := pendientes(context.Background(), pool)
	var procesados int
	_ = pool.QueryRow(context.Background(),
		`SELECT count(*) FROM outbox_events WHERE status = 'PROCESSED'`).Scan(&procesados)

	fmt.Println("\n=========== RESUMEN TRANSACTIONAL OUTBOX ===========")
	fmt.Printf("Tiempo total            : %v\n", time.Since(inicio).Round(time.Millisecond))
	fmt.Printf("Operaciones commit OK   : %d\n", st.cmdOK.Load())
	fmt.Printf("Rechazadas (saldo)      : %d\n", st.cmdRechazados.Load())
	fmt.Printf("Proyectados en Scylla   : %d (fallos transitorios: %d)\n", st.proyectados.Load(), st.falloScylla.Load())
	fmt.Printf("outbox PROCESSED / PEND : %d / %d\n", procesados, pend)
	if int64(procesados) == st.cmdOK.Load() && pend == 0 {
		fmt.Println("RESULTADO: SIN PÉRDIDA (eventos commit == eventos proyectados)")
	} else {
		fmt.Println("RESULTADO: revisar, hay eventos sin proyectar")
	}
	fmt.Println("====================================================")
}
