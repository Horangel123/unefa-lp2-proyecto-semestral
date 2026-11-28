package application

import (
	"errors"

	"unefa-lp2/lab2_arquitectura_hexagonal/internal/domain"
	"unefa-lp2/lab2_arquitectura_hexagonal/internal/ports"
)

type ServicioRecarga struct {
	repositorio ports.RepositorioTransacciones
	pasarela    ports.PasarelaPagoBancaria
	auditoria   ports.NotificadorAuditoria
}

func NuevoServicioRecarga(
	repositorio ports.RepositorioTransacciones,
	pasarela ports.PasarelaPagoBancaria,
	auditoria ports.NotificadorAuditoria,
) *ServicioRecarga {
	return &ServicioRecarga{
		repositorio: repositorio,
		pasarela:    pasarela,
		auditoria:   auditoria,
	}
}

func (s *ServicioRecarga) EjecutarRecarga(
	id string,
	idempotencyKey string,
	msisdn string,
	montoCentavos int64,
) (*domain.TransaccionRecarga, error) {

	if idempotencyKey == "" {
		return nil, errors.New("la clave de idempotencia es obligatoria")
	}

	// 1. Comprobar si la clave ya fue procesada.
	existente, err := s.repositorio.BuscarPorIdempotencyKey(idempotencyKey)
	if err != nil {
		return nil, err
	}

	// 2. Si existe, devolver la transaccion original.
	// No se vuelve a realizar el debito.
	if existente != nil {
		return existente, nil
	}

	// 3. Crear y validar la transaccion.
	transaccion, err := domain.NuevaTransaccionRecarga(
		id,
		idempotencyKey,
		msisdn,
		montoCentavos,
	)
	if err != nil {
		return nil, err
	}

	// 4. Procesar el debito bancario.
	err = s.pasarela.Debitar(msisdn, montoCentavos)

	if err != nil {
		if errorEstado, errEstado := s.rechazarYGuardar(transaccion); errEstado != nil {
			return nil, errEstado
		} else {
			return transaccion, errorEstado
		}
	}

	// 5. Aprobar la transaccion.
	if err := transaccion.Aprobar(); err != nil {
		return nil, err
	}

	// 6. Guardar el resultado.
	if err := s.repositorio.Guardar(transaccion); err != nil {
		return nil, err
	}

	// 7. Notificar el resultado para auditoria.
	if err := s.auditoria.Notificar(transaccion); err != nil {
		return transaccion, err
	}

	return transaccion, nil
}

func (s *ServicioRecarga) rechazarYGuardar(
	transaccion *domain.TransaccionRecarga,
) (error, error) {

	if err := transaccion.Rechazar(); err != nil {
		return nil, err
	}

	if err := s.repositorio.Guardar(transaccion); err != nil {
		return nil, err
	}

	if err := s.auditoria.Notificar(transaccion); err != nil {
		return nil, err
	}

	return errors.New("el debito bancario fue rechazado"), nil
}
