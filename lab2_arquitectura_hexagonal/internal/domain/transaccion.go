package domain

import (
	"errors"
	"regexp"
)

type EstadoTransaccion string

const (
	EstadoPendiente EstadoTransaccion = "PENDIENTE"
	EstadoAprobada  EstadoTransaccion = "APROBADA"
	EstadoRechazada EstadoTransaccion = "RECHAZADA"
)

type TransaccionRecarga struct {
	ID             string
	IdempotencyKey string
	MSISDN         string
	MontoCentavos  int64
	Estado         EstadoTransaccion
}

var patronE164 = regexp.MustCompile(`^\+[1-9]\d{6,14}$`)

func NuevaTransaccionRecarga(
	id string,
	idempotencyKey string,
	msisdn string,
	montoCentavos int64,
) (*TransaccionRecarga, error) {

	if id == "" {
		return nil, errors.New("el ID de la transaccion es obligatorio")
	}

	if idempotencyKey == "" {
		return nil, errors.New("la clave de idempotencia es obligatoria")
	}

	if !patronE164.MatchString(msisdn) {
		return nil, errors.New("el numero telefonico debe cumplir el formato E.164")
	}

	if montoCentavos < 100 {
		return nil, errors.New("el monto minimo es de 100 centavos")
	}

	return &TransaccionRecarga{
		ID:             id,
		IdempotencyKey: idempotencyKey,
		MSISDN:         msisdn,
		MontoCentavos:  montoCentavos,
		Estado:         EstadoPendiente,
	}, nil
}

func (t *TransaccionRecarga) Aprobar() error {
	if t.Estado != EstadoPendiente {
		return errors.New("solo se pueden aprobar transacciones pendientes")
	}

	t.Estado = EstadoAprobada
	return nil
}

func (t *TransaccionRecarga) Rechazar() error {
	if t.Estado != EstadoPendiente {
		return errors.New("solo se pueden rechazar transacciones pendientes")
	}

	t.Estado = EstadoRechazada
	return nil
}
