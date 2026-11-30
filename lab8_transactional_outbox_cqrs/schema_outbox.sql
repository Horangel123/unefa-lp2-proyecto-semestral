CREATE TABLE IF NOT EXISTS abonados_bcnf (
    msisdn  text PRIMARY KEY,
    nombre  text NOT NULL DEFAULT 'N/D',
    saldo   numeric(14,2) NOT NULL DEFAULT 0 CHECK (saldo >= 0)
);

CREATE TABLE IF NOT EXISTS transacciones_bss (
    id_transaccion bigserial PRIMARY KEY,
    msisdn         text NOT NULL REFERENCES abonados_bcnf(msisdn),
    tipo           text NOT NULL CHECK (tipo IN ('RECARGA','CONSUMO')),
    monto          numeric(14,2) NOT NULL,
    created_at     timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS outbox_events (
    event_id      uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    aggregate_id  text NOT NULL,
    event_type    text NOT NULL,
    payload_jsonb jsonb NOT NULL,
    status        text NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING','PROCESSED')),
    created_at    timestamptz NOT NULL DEFAULT clock_timestamp(),
    processed_at  timestamptz
);

-- Índice parcial: el polling solo recorre lo pendiente.
CREATE INDEX IF NOT EXISTS idx_outbox_pending
    ON outbox_events (created_at) WHERE status = 'PENDING';

-- Abonados de prueba (msisdn 584120000000 .. 584120000099) con saldo 1000.
INSERT INTO abonados_bcnf (msisdn, nombre, saldo)
SELECT format('58412%07s', lpad(i::text, 7, '0')), 'Abonado ' || i, 1000
FROM generate_series(0, 99) AS i
ON CONFLICT DO NOTHING;
