package main

import (
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// =====================================================
// 1. VALUE OBJECT: DINERO
// =====================================================

type Dinero struct {
	MontoCentavos int64
	Moneda        string
}

func NuevoDinero(monto int64, moneda string) (Dinero, error) {
	if monto < 0 {
		return Dinero{}, errors.New("el monto no puede ser negativo")
	}

	if moneda == "" {
		return Dinero{}, errors.New("la moneda es obligatoria")
	}

	return Dinero{
		MontoCentavos: monto,
		Moneda:        moneda,
	}, nil
}

func (d Dinero) Sumar(otro Dinero) (Dinero, error) {
	if d.Moneda != otro.Moneda {
		return Dinero{}, errors.New("monedas diferentes")
	}

	if otro.MontoCentavos > 0 &&
		d.MontoCentavos > int64(^uint64(0)>>1)-otro.MontoCentavos {
		return Dinero{}, errors.New("desbordamiento en la suma")
	}

	return Dinero{
		MontoCentavos: d.MontoCentavos + otro.MontoCentavos,
		Moneda:        d.Moneda,
	}, nil
}

func (d Dinero) Restar(otro Dinero) (Dinero, error) {
	if d.Moneda != otro.Moneda {
		return Dinero{}, errors.New("monedas diferentes")
	}

	if otro.MontoCentavos > d.MontoCentavos {
		return Dinero{}, errors.New("saldo insuficiente")
	}

	return Dinero{
		MontoCentavos: d.MontoCentavos - otro.MontoCentavos,
		Moneda:        d.Moneda,
	}, nil
}

// =====================================================
// 2. DOMAIN EVENT: CARGO APLICADO
// =====================================================

type CargoAplicadoEvent struct {
	SuscripcionID string
	Monto         Dinero
	Fecha         time.Time
}

// =====================================================
// 3. AGGREGATE ROOT: SUSCRIPCION 5G
// =====================================================

type Suscripcion5G struct {
	ID      string
	Abonado string
	Saldo   Dinero
	eventos []CargoAplicadoEvent
	mu      sync.Mutex
}

func (s *Suscripcion5G) AplicarCargo(monto Dinero) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	nuevoSaldo, err := s.Saldo.Restar(monto)
	if err != nil {
		return err
	}

	s.Saldo = nuevoSaldo

	evento := CargoAplicadoEvent{
		SuscripcionID: s.ID,
		Monto:         monto,
		Fecha:         time.Now(),
	}

	s.eventos = append(s.eventos, evento)

	return nil
}

func (s *Suscripcion5G) ObtenerEventos() []CargoAplicadoEvent {
	s.mu.Lock()
	defer s.mu.Unlock()

	eventos := make([]CargoAplicadoEvent, len(s.eventos))
	copy(eventos, s.eventos)

	return eventos
}

// =====================================================
// 4. CIRCUIT BREAKER
// =====================================================

type EstadoCircuitBreaker string

const (
	CLOSED    EstadoCircuitBreaker = "CLOSED"
	OPEN      EstadoCircuitBreaker = "OPEN"
	HALF_OPEN EstadoCircuitBreaker = "HALF-OPEN"
)

type CircuitBreaker struct {
	mu            sync.Mutex
	estado        EstadoCircuitBreaker
	fallos        int
	umbralFallos  int
	tiempoEspera  time.Duration
	abiertoDesde  time.Time
	pruebaEnCurso bool
}

func NuevoCircuitBreaker(umbral int, espera time.Duration) *CircuitBreaker {
	if umbral < 1 {
		umbral = 1
	}

	return &CircuitBreaker{
		estado:       CLOSED,
		umbralFallos: umbral,
		tiempoEspera: espera,
	}
}

func (cb *CircuitBreaker) PermitirSolicitud() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if cb.estado == OPEN {
		if time.Since(cb.abiertoDesde) < cb.tiempoEspera {
			return false
		}

		cb.estado = HALF_OPEN
	}

	if cb.estado == HALF_OPEN {
		if cb.pruebaEnCurso {
			return false
		}

		cb.pruebaEnCurso = true
		return true
	}

	return true
}

func (cb *CircuitBreaker) RegistrarExito() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.estado = CLOSED
	cb.fallos = 0
	cb.pruebaEnCurso = false
}

func (cb *CircuitBreaker) RegistrarFallo() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.fallos++
	cb.pruebaEnCurso = false

	if cb.estado == HALF_OPEN || cb.fallos >= cb.umbralFallos {
		cb.estado = OPEN
		cb.abiertoDesde = time.Now()
	}
}

func (cb *CircuitBreaker) ObtenerEstado() EstadoCircuitBreaker {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	return cb.estado
}

// =====================================================
// 5. BACKOFF FULL JITTER
// =====================================================

const (
	tiempoBase = 100 * time.Millisecond
	tiempoMax  = 5 * time.Second
)

func BackoffFullJitter(attempt int) time.Duration {
	if attempt < 0 {
		attempt = 0
	}

	limite := tiempoBase

	for i := 0; i < attempt; i++ {
		if limite >= tiempoMax/2 {
			limite = tiempoMax
			break
		}

		limite *= 2
	}

	if limite > tiempoMax {
		limite = tiempoMax
	}

	espera := rand.Int63n(int64(limite) + 1)

	return time.Duration(espera)
}

// =====================================================
// 6. SERVICIOS DE LA SAGA
// =====================================================

// ServicioBSS simula los servicios de billetera,
// aprovisionamiento QoS y facturacion.

type ServicioBSS struct {
	mu sync.Mutex

	billeteras map[string]Dinero
	qos        map[string]bool
	facturas   map[string]bool

	operacionesProcesadas map[string]bool
}

func NuevoServicioBSS() *ServicioBSS {
	return &ServicioBSS{
		billeteras:            make(map[string]Dinero),
		qos:                   make(map[string]bool),
		facturas:              make(map[string]bool),
		operacionesProcesadas: make(map[string]bool),
	}
}

// RegistrarAbonado crea una billetera para un abonado.
func (s *ServicioBSS) RegistrarAbonado(id string, saldo Dinero) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.billeteras[id] = saldo
}

// T1: debitar dinero de la billetera.
func (s *ServicioBSS) Debitar(
	abonado string,
	monto Dinero,
	idempotencyKey string,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.operacionesProcesadas[idempotencyKey] {
		return nil
	}

	saldo, existe := s.billeteras[abonado]
	if !existe {
		return errors.New("billetera no encontrada")
	}

	nuevoSaldo, err := saldo.Restar(monto)
	if err != nil {
		return err
	}

	s.billeteras[abonado] = nuevoSaldo
	s.operacionesProcesadas[idempotencyKey] = true

	fmt.Println("T1: Billetera debitada correctamente.")

	return nil
}

// C1: devolver el dinero debitado.
func (s *ServicioBSS) Reembolsar(
	abonado string,
	monto Dinero,
	idempotencyKey string,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.operacionesProcesadas[idempotencyKey] {
		return nil
	}

	saldo, existe := s.billeteras[abonado]
	if !existe {
		return errors.New("billetera no encontrada")
	}

	nuevoSaldo, err := saldo.Sumar(monto)
	if err != nil {
		return err
	}

	s.billeteras[abonado] = nuevoSaldo
	s.operacionesProcesadas[idempotencyKey] = true

	fmt.Println("C1: Dinero devuelto a la billetera.")

	return nil
}

// T2: aprovisionar el servicio QoS 5G.
func (s *ServicioBSS) AprovisionarQoS(
	sesion string,
	idempotencyKey string,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.operacionesProcesadas[idempotencyKey] {
		return nil
	}

	s.qos[sesion] = true
	s.operacionesProcesadas[idempotencyKey] = true

	fmt.Println("T2: QoS 5G aprovisionado correctamente.")

	return nil
}

// C2: revertir el aprovisionamiento QoS.
func (s *ServicioBSS) DesaprovisionarQoS(
	sesion string,
	idempotencyKey string,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.operacionesProcesadas[idempotencyKey] {
		return nil
	}

	s.qos[sesion] = false
	s.operacionesProcesadas[idempotencyKey] = true

	fmt.Println("C2: Aprovisionamiento QoS revertido.")

	return nil
}

// T3: emitir la factura.
func (s *ServicioBSS) EmitirFactura(
	sesion string,
	idempotencyKey string,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.operacionesProcesadas[idempotencyKey] {
		return nil
	}

	s.facturas[sesion] = true
	s.operacionesProcesadas[idempotencyKey] = true

	fmt.Println("T3: Factura emitida correctamente.")

	return nil
}

// Consultar el saldo de una billetera.
func (s *ServicioBSS) ObtenerSaldo(abonado string) Dinero {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.billeteras[abonado]
}

// Consultar si QoS está activo.
func (s *ServicioBSS) TieneQoS(sesion string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.qos[sesion]
}

// Consultar si existe una factura.
func (s *ServicioBSS) TieneFactura(sesion string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.facturas[sesion]
}

// =====================================================
// 7. SAGA ORCHESTRATOR
// =====================================================

type SagaOrchestrator struct {
	servicio *ServicioBSS
}

func NuevoSagaOrchestrator(servicio *ServicioBSS) *SagaOrchestrator {
	return &SagaOrchestrator{
		servicio: servicio,
	}
}

// Ejecutar coordina las tres transacciones.
//
// fallarT2 y fallarT3 permiten simular errores
// para demostrar las compensaciones.
func (s *SagaOrchestrator) Ejecutar(
	abonado string,
	sesion string,
	monto Dinero,
	sagaID string,
	fallarT2 bool,
	fallarT3 bool,
) error {

	fmt.Println("\nIniciando Saga:", sagaID)

	// T1: debitar billetera.
	err := s.servicio.Debitar(
		abonado,
		monto,
		sagaID+":T1",
	)

	if err != nil {
		return fmt.Errorf("T1 fallo: %w", err)
	}

	// T2: aprovisionar QoS.
	if fallarT2 {
		err = errors.New("fallo simulado en aprovisionamiento QoS")
	} else {
		err = s.servicio.AprovisionarQoS(
			sesion,
			sagaID+":T2",
		)
	}

	if err != nil {
		fmt.Println("Error en T2:", err)
		fmt.Println("Ejecutando compensacion C1...")

		errCompensacion := s.servicio.Reembolsar(
			abonado,
			monto,
			sagaID+":C1",
		)

		if errCompensacion != nil {
			return fmt.Errorf(
				"T2 fallo: %v; C1 fallo: %w",
				err,
				errCompensacion,
			)
		}

		return fmt.Errorf("Saga cancelada por fallo en T2: %w", err)
	}

	// T3: emitir factura.
	if fallarT3 {
		err = errors.New("fallo simulado al emitir factura")
	} else {
		err = s.servicio.EmitirFactura(
			sesion,
			sagaID+":T3",
		)
	}

	if err != nil {
		fmt.Println("Error en T3:", err)
		fmt.Println("Ejecutando compensaciones en orden inverso...")

		// C2: revertir QoS.
		errC2 := s.servicio.DesaprovisionarQoS(
			sesion,
			sagaID+":C2",
		)

		// C1: devolver el dinero.
		errC1 := s.servicio.Reembolsar(
			abonado,
			monto,
			sagaID+":C1",
		)

		if errC2 != nil || errC1 != nil {
			return fmt.Errorf(
				"T3 fallo (%v); errores en compensaciones: C2=%v, C1=%v",
				err,
				errC2,
				errC1,
			)
		}

		return fmt.Errorf("Saga cancelada por fallo en T3: %w", err)
	}

	fmt.Println("Saga completada correctamente.")

	return nil
}

// =====================================================
// 8. PRUEBA DEL CIRCUIT BREAKER
// =====================================================

func probarCircuitBreaker() {
	cb := NuevoCircuitBreaker(3, 2*time.Second)

	fmt.Println("\n=== PRUEBA CIRCUIT BREAKER ===")
	fmt.Println("Estado inicial:", cb.ObtenerEstado())

	cb.RegistrarFallo()
	cb.RegistrarFallo()
	cb.RegistrarFallo()

	fmt.Println("Estado despues de 3 fallos:", cb.ObtenerEstado())
	fmt.Println("¿Permite solicitudes?:", cb.PermitirSolicitud())

	time.Sleep(2 * time.Second)

	fmt.Println("¿Permite prueba de recuperacion?:", cb.PermitirSolicitud())
	fmt.Println("Estado actual:", cb.ObtenerEstado())

	cb.RegistrarExito()
	fmt.Println("Estado despues de recuperacion:", cb.ObtenerEstado())
}

// =====================================================
// 9. PRUEBA BACKOFF FULL JITTER
// =====================================================

func probarBackoffFullJitter() {
	fmt.Println("\n=== PRUEBA BACKOFF FULL JITTER ===")

	for intento := 0; intento < 7; intento++ {
		espera := BackoffFullJitter(intento)

		fmt.Printf(
			"Intento %d: espera aleatoria de %v\n",
			intento,
			espera,
		)

		if espera < 0 || espera > tiempoMax {
			fmt.Println("ERROR: tiempo fuera del limite permitido")
			return
		}
	}

	fmt.Println("Backoff Full Jitter validado.")
}

// =====================================================
// 10. PRUEBAS DE LA SAGA
// =====================================================

func probarSaga() {
	fmt.Println("\n=== PRUEBAS SAGA ORCHESTRATOR ===")

	servicio := NuevoServicioBSS()
	saga := NuevoSagaOrchestrator(servicio)

	monto, _ := NuevoDinero(2500, "USD")
	saldoInicial, _ := NuevoDinero(10000, "USD")

	// Registrar tres abonados independientes.
	servicio.RegistrarAbonado("ABO-EXITOSO", saldoInicial)
	servicio.RegistrarAbonado("ABO-FALLA-T2", saldoInicial)
	servicio.RegistrarAbonado("ABO-FALLA-T3", saldoInicial)

	// -------------------------------------------------
	// ESCENARIO 1: TODAS LAS TRANSACCIONES EXITOSAS
	// -------------------------------------------------

	fmt.Println("\n--- ESCENARIO 1: SAGA EXITOSA ---")

	err := saga.Ejecutar(
		"ABO-EXITOSO",
		"SES-001",
		monto,
		"SAGA-001",
		false,
		false,
	)

	if err != nil {
		fmt.Println("Resultado:", err)
	} else {
		fmt.Println("Resultado: Exito")
	}

	fmt.Println(
		"Saldo final:",
		servicio.ObtenerSaldo("ABO-EXITOSO").MontoCentavos,
		"centavos",
	)
	fmt.Println("QoS activo:", servicio.TieneQoS("SES-001"))
	fmt.Println("Factura emitida:", servicio.TieneFactura("SES-001"))

	// -------------------------------------------------
	// ESCENARIO 2: FALLA T2, SE EJECUTA C1
	// -------------------------------------------------

	fmt.Println("\n--- ESCENARIO 2: FALLA EN T2 ---")

	err = saga.Ejecutar(
		"ABO-FALLA-T2",
		"SES-002",
		monto,
		"SAGA-002",
		true,
		false,
	)

	if err != nil {
		fmt.Println("Resultado:", err)
	}

	fmt.Println(
		"Saldo despues de compensar:",
		servicio.ObtenerSaldo("ABO-FALLA-T2").MontoCentavos,
		"centavos",
	)
	fmt.Println("QoS activo:", servicio.TieneQoS("SES-002"))
	fmt.Println("Factura emitida:", servicio.TieneFactura("SES-002"))

	// -------------------------------------------------
	// ESCENARIO 3: FALLA T3, SE EJECUTAN C2 Y C1
	// -------------------------------------------------

	fmt.Println("\n--- ESCENARIO 3: FALLA EN T3 ---")

	err = saga.Ejecutar(
		"ABO-FALLA-T3",
		"SES-003",
		monto,
		"SAGA-003",
		false,
		true,
	)

	if err != nil {
		fmt.Println("Resultado:", err)
	}

	fmt.Println(
		"Saldo despues de compensar:",
		servicio.ObtenerSaldo("ABO-FALLA-T3").MontoCentavos,
		"centavos",
	)
	fmt.Println("QoS activo:", servicio.TieneQoS("SES-003"))
	fmt.Println("Factura emitida:", servicio.TieneFactura("SES-003"))
}

// =====================================================
// 11. PROGRAMA PRINCIPAL
// =====================================================

func main() {
	fmt.Println("=== SISTEMA DE FACTURACION 5G ===")

	saldoInicial, err := NuevoDinero(10000, "USD")
	if err != nil {
		panic(err)
	}

	suscripcion := Suscripcion5G{
		ID:      "SUB-001",
		Abonado: "ABO-001",
		Saldo:   saldoInicial,
	}

	cargo, err := NuevoDinero(2500, "USD")
	if err != nil {
		panic(err)
	}

	err = suscripcion.AplicarCargo(cargo)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf(
		"Saldo disponible: %d centavos %s\n",
		suscripcion.Saldo.MontoCentavos,
		suscripcion.Saldo.Moneda,
	)

	fmt.Println("Eventos generados:")

	for _, evento := range suscripcion.ObtenerEventos() {
		fmt.Printf(
			"Cargo aplicado: %d centavos a %s\n",
			evento.Monto.MontoCentavos,
			evento.SuscripcionID,
		)
	}

	probarCircuitBreaker()
	probarBackoffFullJitter()
	probarSaga()
}
