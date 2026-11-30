package main

import (
 "fmt"
 "sync"
 "sync/atomic"
 "time"
)

type ProcesadorTransaccion interface { Procesar(Transaccion) ResultadoAuditoria }
type Transaccion struct { ID int; Cliente string; MontoCentavos int64; EsInternacional bool }
type ResultadoAuditoria struct { TransaccionID int; Aprobada bool; Riesgo string; Detalle string }
type MotorAntifraude struct { procesadas atomic.Int64; rechazadas atomic.Int64 }

func (m *MotorAntifraude) Procesar(tx Transaccion) ResultadoAuditoria {
 if tx.MontoCentavos >= 500000 || tx.EsInternacional {
  m.rechazadas.Add(1)
  return ResultadoAuditoria{tx.ID, false, "ALTO", "Transacción enviada a revisión antifraude"}
 }
 m.procesadas.Add(1)
 return ResultadoAuditoria{tx.ID, true, "BAJO", "Transacción aprobada"}
}

func EjecutarWorkerPool(p ProcesadorTransaccion, transacciones []Transaccion, workers int) []ResultadoAuditoria {
 if workers < 1 { workers = 1 }
 jobs := make(chan Transaccion)
 results := make(chan ResultadoAuditoria)
 var wg sync.WaitGroup
 for i := 0; i < workers; i++ {
  wg.Add(1)
  go func() {
   defer wg.Done()
   for tx := range jobs { time.Sleep(10*time.Millisecond); results <- p.Procesar(tx) }
  }()
 }
 go func() { wg.Wait(); close(results) }()
 go func() { for _, tx := range transacciones { jobs <- tx }; close(jobs) }()
 auditoria := make([]ResultadoAuditoria, 0, len(transacciones))
 for r := range results { auditoria = append(auditoria, r) }
 return auditoria
}

func main() {
 txs := []Transaccion{
  {101,"CLI-01",12500,false},{102,"CLI-02",650000,false},
  {103,"CLI-03",8900,true},{104,"CLI-04",42000,false},
  {105,"CLI-05",78000,false},{106,"CLI-06",510000,false},
  {107,"CLI-07",30000,false},{108,"CLI-08",9900,false},
 }
 motor := &MotorAntifraude{}
 resultados := EjecutarWorkerPool(motor, txs, 4)
 fmt.Println("=== AUDITORÍA DE TRANSACCIONES (GO WORKER POOL) ===")
 for _, r := range resultados {
  estado := "APROBADA"; if !r.Aprobada { estado = "RECHAZADA / REVISIÓN" }
  fmt.Printf("TX %d | %s | Riesgo: %s | %s\n", r.TransaccionID, estado, r.Riesgo, r.Detalle)
 }
 fmt.Printf("\nProcesadas: %d | Rechazadas: %d | Total: %d\n", motor.procesadas.Load(), motor.rechazadas.Load(), motor.procesadas.Load()+motor.rechazadas.Load())
}
