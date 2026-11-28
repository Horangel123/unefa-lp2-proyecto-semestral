package ports

import "unefa-lp2/lab2_arquitectura_hexagonal/internal/domain"

// RepositorioTransacciones define las operaciones
// necesarias para almacenar y consultar transacciones.
type RepositorioTransacciones interface {
	BuscarPorIdempotencyKey(clave string) (*domain.TransaccionRecarga, error)
	Guardar(transaccion *domain.TransaccionRecarga) error
}

// PasarelaPagoBancaria representa el servicio externo
// encargado de procesar los pagos de las recargas.
type PasarelaPagoBancaria interface {
	Debitar(msisdn string, montoCentavos int64) error
}

// NotificadorAuditoria permite registrar los eventos
// relacionados con las transacciones.
type NotificadorAuditoria interface {
	Notificar(transaccion *domain.TransaccionRecarga) error
}
