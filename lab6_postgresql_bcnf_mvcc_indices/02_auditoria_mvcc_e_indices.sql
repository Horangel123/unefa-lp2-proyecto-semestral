
-- ============================================================
-- LABORATORIO 6: AUDITORIA MVCC E INDICES
-- PostgreSQL 16
-- ============================================================

-- 1. PREPARACION DE DATOS
-- ============================================================

-- Retirar el indice GIN anterior para poder comparar
-- correctamente la consulta antes y despues de crearlo.
DROP INDEX IF EXISTS idx_tx_metadata_gin;


-- Crear 1000 abonados de prueba.
INSERT INTO abonados_bcnf (
    documento,
    nombre,
    email,
    saldo_centavos
)
SELECT
    'DOC-' || serie,
    'Abonado ' || serie,
    'abonado' || serie || '@unefa.edu',
    100000
FROM generate_series(1, 1000) AS serie
ON CONFLICT (documento) DO NOTHING;


-- Crear tres planes de prueba.
INSERT INTO catalogo_planes_bcnf (
    codigo_plan,
    nombre_plan,
    precio_centavos,
    moneda,
    velocidad_mbps
)
VALUES
    ('PLAN-5G-01', 'Plan 5G Basico', 5000, 'USD', 100),
    ('PLAN-5G-02', 'Plan 5G Avanzado', 10000, 'USD', 500),
    ('PLAN-5G-03', 'Plan 5G Premium', 15000, 'USD', 1000)
ON CONFLICT (codigo_plan) DO NOTHING;


-- 2. GENERAR 50.000 TRANSACCIONES
-- ============================================================

INSERT INTO transacciones_bss (
    abonado_id,
    plan_id,
    idempotency_key,
    tipo,
    estado,
    monto_centavos,
    metadata_jsonb,
    created_at
)
SELECT
    a.abonado_id,
    p.plan_id,
    'TX-' || g.serie,
    CASE
        WHEN g.serie % 2 = 0 THEN 'CONSUMO_DATOS'
        ELSE 'RECARGA'
    END,
    'COMPLETADA',
    5000 + (g.serie % 10000),
    CASE
        WHEN g.serie % 997 = 0 THEN
            '{"antena_5g":"CCS-NORTE-01","roaming":true}'::jsonb
        ELSE
            jsonb_build_object(
                'antena_5g',
                CASE
                    WHEN g.serie % 2 = 0
                    THEN 'CCS-SUR-01'
                    ELSE 'CCS-CENTRO-01'
                END,
                'roaming',
                false
            )
    END,
    NOW() - ((50000 - g.serie) * INTERVAL '1 second')
FROM generate_series(1, 50000) AS g(serie)
JOIN abonados_bcnf a
    ON a.abonado_id = ((g.serie - 1) % 1000) + 1
JOIN catalogo_planes_bcnf p
    ON p.codigo_plan = CASE
        WHEN g.serie % 3 = 0 THEN 'PLAN-5G-03'
        WHEN g.serie % 3 = 1 THEN 'PLAN-5G-01'
        ELSE 'PLAN-5G-02'
    END
ON CONFLICT (idempotency_key) DO NOTHING;


-- Actualizar estadisticas.
ANALYZE abonados_bcnf;
ANALYZE catalogo_planes_bcnf;
ANALYZE transacciones_bss;


-- Verificar cantidad de transacciones.
SELECT COUNT(*) AS total_transacciones
FROM transacciones_bss;


-- 3. DEMOSTRACION DE MVCC
-- ============================================================

-- Consultar version inicial.
SELECT
    ctid,
    xmin,
    xmax,
    saldo_centavos
FROM abonados_bcnf
WHERE abonado_id = 1;

-- Actualizar el saldo.
UPDATE abonados_bcnf
SET saldo_centavos = saldo_centavos + 100
WHERE abonado_id = 1;

-- Consultar nueva version.
SELECT
    ctid,
    xmin,
    xmax,
    saldo_centavos
FROM abonados_bcnf
WHERE abonado_id = 1;


-- 4. CONSULTA JSONB ANTES DEL INDICE GIN
-- ============================================================

EXPLAIN (ANALYZE, BUFFERS)
SELECT
    transaccion_id,
    abonado_id,
    monto_centavos
FROM transacciones_bss
WHERE metadata_jsonb @> '{"antena_5g":"CCS-NORTE-01","roaming":true}';


-- 5. CREACION DE INDICES
-- ============================================================

-- GIN: busquedas dentro de documentos JSONB.
CREATE INDEX IF NOT EXISTS idx_tx_metadata_gin
ON transacciones_bss
USING GIN (metadata_jsonb jsonb_path_ops);

-- BRIN: busquedas sobre fechas ordenadas.
CREATE INDEX IF NOT EXISTS idx_tx_created_brin
ON transacciones_bss
USING BRIN (created_at);

-- B-Tree: busquedas por abonado y fecha.
CREATE INDEX IF NOT EXISTS idx_tx_abonado_created_btree
ON transacciones_bss (abonado_id, created_at);

ANALYZE transacciones_bss;


-- 6. CONSULTA JSONB DESPUES DEL INDICE GIN
-- ============================================================

EXPLAIN (ANALYZE, BUFFERS)
SELECT
    transaccion_id,
    abonado_id,
    monto_centavos
FROM transacciones_bss
WHERE metadata_jsonb @> '{"antena_5g":"CCS-NORTE-01","roaming":true}';


-- 7. VERIFICACION DE LOS INDICES
-- ============================================================

SELECT
    indexname,
    indexdef
FROM pg_indexes
WHERE tablename = 'transacciones_bss'
ORDER BY indexname;
