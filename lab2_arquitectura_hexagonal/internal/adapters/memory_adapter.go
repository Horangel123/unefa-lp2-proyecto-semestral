package adapters

import (
	"errors"
	"sync"

	"unefa-lp2/lab2_arquitectura_hexagonal/internal/domain"
)

// MemoryAdapter implementa el repositorio,
// la pasarela bancaria y la auditoria en memoria.
type MemoryAdapter struct {
	mu               sync.RWMutex
	transacciones    map[string]*domain.TransaccionRecarga
	cantidadDebitos  int
	rechazarDebito   bool
	eventosAuditoria []string
}

// NuevoMemoryAdapter inicializa el adaptador.
func NuevoMemoryAdapter() *MemoryAdapter {
	return &MemoryAdapter{
		transacciones: make(map[string]*domain.TransaccionRecarga),
	}
}

// BuscarPorIdempotencyKey consulta una transaccion existente.
func (m *MemoryAdapter) BuscarPorIdempotencyKey(
	clave string,
) (*domain.TransaccionRecarga, error) {

	m.mu.RLock()
	defer m.mu.RUnlock()

	transaccion, encontrada := m.transacciones[clave]

	if !encontrada {
		return nil, nil
	}

	return transaccion, nil
}

// Guardar almacena una transaccion en memoria.
func (m *MemoryAdapter) Guardar(
	transaccion *domain.TransaccionRecarga,
) error {

	m.mu.Lock()
	defer m.mu.Unlock()

	m.transacciones[transaccion.IdempotencyKey] = transaccion

	return nil
}

// Debitar simula el debito de una pasarela bancaria.
func (m *MemoryAdapter) Debitar(
	msisdn string,
	montoCentavos int64,
) error {

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.rechazarDebito {
		return errors.New("fondos insuficientes o debito rechazado")
	}

	m.cantidadDebitos++

	return nil
}

// Notificar registra un evento de auditoria.
func (m *MemoryAdapter) Notificar(
	transaccion *domain.TransaccionRecarga,
) error {

	m.mu.Lock()
	defer m.mu.Unlock()

	evento := transaccion.ID + ":" + string(transaccion.Estado)

	m.eventosAuditoria = append(m.eventosAuditoria, evento)

	return nil
}

// CantidadDebitos permite consultar cuantos debitos se realizaron.
func (m *MemoryAdapter) CantidadDebitos() int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.cantidadDebitos
}

// EstablecerRechazo permite simular un rechazo bancario.
func (m *MemoryAdapter) EstablecerRechazo(rechazar bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.rechazarDebito = rechazar
}

// CantidadEventosAuditoria devuelve los eventos registrados.
func (m *MemoryAdapter) CantidadEventosAuditoria() int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return len(m.eventosAuditoria)
}
