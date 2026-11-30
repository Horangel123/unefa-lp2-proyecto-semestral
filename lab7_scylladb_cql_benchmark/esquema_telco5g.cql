CREATE KEYSPACE IF NOT EXISTS unefa_telco_5g
WITH replication = {
    'class': 'NetworkTopologyStrategy',
    'datacenter1': 3
}
AND durable_writes = true;

USE unefa_telco_5g;

-- ---------------------------------------------------------------------
-- Query-First: la consulta que guía el diseño es
--   "CDRs de un abonado (msisdn) en un día, del más reciente al más antiguo"
--
--   SELECT * FROM cdr_por_abonado_dia
--   WHERE msisdn = '584121234567' AND bucket_fecha = '2026-11-29'
--   LIMIT 100;
--
-- Partition key  : (msisdn, bucket_fecha)  -> time-bucketing diario: evita
--                  particiones que crecen sin límite por abonado.
-- Clustering key : timestamp_evento DESC, id_cdr ASC -> orden cronológico
--                  inverso; id_cdr desempata eventos en el mismo instante.
-- ---------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS cdr_por_abonado_dia (
    msisdn            text,
    bucket_fecha      date,
    timestamp_evento  timestamp,
    id_cdr            uuid,
    tipo_servicio     text,      -- VOZ | SMS | DATOS_5G
    celda_id          text,
    destino           text,
    duracion_seg      int,
    bytes_subida      bigint,
    bytes_bajada      bigint,
    PRIMARY KEY ((msisdn, bucket_fecha), timestamp_evento, id_cdr)
) WITH CLUSTERING ORDER BY (timestamp_evento DESC, id_cdr ASC)
  AND compaction = {
        'class': 'TimeWindowCompactionStrategy',
        'compaction_window_unit': 'DAYS',
        'compaction_window_size': 1       -- 1 ventana por bucket diario
      }
  AND default_time_to_live = 2592000      -- 30 días (en segundos)
  AND gc_grace_seconds = 3600             -- datos con TTL, sin deletes explícitos
  AND comment = 'CDR 5G por abonado y día (TWCS + TTL 30d)';
