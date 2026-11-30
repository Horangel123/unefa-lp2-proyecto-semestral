package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand"
	"sort"
	"sync"
	"time"

	"github.com/gocql/gocql"
)

const W = 16 // número de goroutines

var servicios = []string{"VOZ", "SMS", "DATOS_5G"}

type resultado struct {
	lat    []time.Duration
	errors int
}

func percentil(ordenado []time.Duration, p float64) time.Duration {
	if len(ordenado) == 0 {
		return 0
	}
	idx := int(math.Ceil(p/100.0*float64(len(ordenado)))) - 1 // nearest-rank
	if idx < 0 {
		idx = 0
	}
	return ordenado[idx]
}

func fmtDur(d time.Duration) string {
	return fmt.Sprintf("%8d µs  (%7.3f ms)", d.Microseconds(), float64(d.Microseconds())/1000.0)
}

func worker(id int, s *gocql.Session, ops, batchSize, subs int, bucket time.Time, out *resultado, wg *sync.WaitGroup) {
	defer wg.Done()
	rng := rand.New(rand.NewSource(time.Now().UnixNano() + int64(id)*7919))
	out.lat = make([]time.Duration, 0, ops)

	const stmt = `INSERT INTO unefa_telco_5g.cdr_por_abonado_dia
		(msisdn, bucket_fecha, timestamp_evento, id_cdr, tipo_servicio,
		 celda_id, destino, duracion_seg, bytes_subida, bytes_bajada)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	for i := 0; i < ops; i++ {
		// Todos los registros del batch comparten (msisdn, bucket_fecha)
		// => una sola partición => batch eficiente (sin coordinación multi-partición).
		msisdn := fmt.Sprintf("58412%07d", rng.Intn(subs))
		base := bucket.Add(time.Duration(rng.Intn(86000)) * time.Second)

		b := s.NewBatch(gocql.UnloggedBatch)
		for j := 0; j < batchSize; j++ {
			ts := base.Add(time.Duration(j) * time.Millisecond)
			b.Query(stmt,
				msisdn, bucket, ts, gocql.TimeUUID(),
				servicios[rng.Intn(len(servicios))],
				fmt.Sprintf("CELL-%04d", rng.Intn(5000)),
				fmt.Sprintf("58414%07d", rng.Intn(9999999)),
				rng.Intn(3600), int64(rng.Intn(1<<20)), int64(rng.Intn(1<<24)),
			)
		}

		t0 := time.Now()
		err := s.ExecuteBatch(b)
		d := time.Since(t0)
		if err != nil {
			out.errors++
			continue
		}
		out.lat = append(out.lat, d)
	}
}

func main() {
	host := flag.String("host", "127.0.0.1", "nodo ScyllaDB")
	totalOps := flag.Int("ops", 20000, "operaciones (batches) totales")
	batchSize := flag.Int("batch", 20, "CDRs por ráfaga/batch")
	subs := flag.Int("subs", 500, "cantidad de abonados distintos")
	flag.Parse()

	cluster := gocql.NewCluster(*host)
	cluster.Keyspace = "unefa_telco_5g"
	cluster.Consistency = gocql.LocalOne // 1 nodo en Docker con RF=3
	cluster.Timeout = 10 * time.Second
	cluster.NumConns = 4
	cluster.PoolConfig.HostSelectionPolicy = gocql.TokenAwareHostPolicy(gocql.RoundRobinHostPolicy())

	session, err := cluster.CreateSession()
	if err != nil {
		log.Fatalf("no se pudo conectar a ScyllaDB: %v", err)
	}
	defer session.Close()

	now := time.Now().UTC()
	bucket := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	opsPorWorker := *totalOps / W
	resultados := make([]resultado, W)
	var wg sync.WaitGroup

	fmt.Printf("Iniciando: %d goroutines | %d ops/goroutine | %d CDR/batch\n", W, opsPorWorker, *batchSize)
	inicio := time.Now()
	for w := 0; w < W; w++ {
		wg.Add(1)
		go worker(w, session, opsPorWorker, *batchSize, *subs, bucket, &resultados[w], &wg)
	}
	wg.Wait()
	total := time.Since(inicio)

	// Consolidar y ordenar latencias
	var todas []time.Duration
	errs := 0
	for _, r := range resultados {
		todas = append(todas, r.lat...)
		errs += r.errors
	}
	if len(todas) == 0 {
		log.Fatalf("sin operaciones exitosas (errores: %d)", errs)
	}
	sort.Slice(todas, func(i, j int) bool { return todas[i] < todas[j] })

	ops := len(todas)
	throughput := float64(ops) / total.Seconds()

	fmt.Println("\n=========== RESULTADOS BENCHMARK SCYLLADB ===========")
	fmt.Printf("Goroutines (W)       : %d\n", W)
	fmt.Printf("Operaciones OK       : %d (errores: %d)\n", ops, errs)
	fmt.Printf("CDRs insertados      : %d\n", ops**batchSize)
	fmt.Printf("Tiempo total         : %v\n", total.Round(time.Millisecond))
	fmt.Printf("Throughput           : %.2f ops/s (%.0f CDR/s)\n", throughput, throughput*float64(*batchSize))
	fmt.Printf("Latencia mín         : %s\n", fmtDur(todas[0]))
	fmt.Printf("P50                  : %s\n", fmtDur(percentil(todas, 50)))
	fmt.Printf("P95                  : %s\n", fmtDur(percentil(todas, 95)))
	fmt.Printf("P99                  : %s\n", fmtDur(percentil(todas, 99)))
	fmt.Printf("Latencia máx         : %s\n", fmtDur(todas[ops-1]))
	fmt.Println("=====================================================")
}
