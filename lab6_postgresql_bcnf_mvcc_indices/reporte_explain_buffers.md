
# LABORATORIO 6: AUDITORIA MVCC E INDICES

## 1. Objetivo

Evaluar el comportamiento de PostgreSQL 16 mediante la normalización de
datos, la generación de 50.000 transacciones y el análisis de MVCC
(Multi-Version Concurrency Control).

También se analiza el rendimiento de consultas JSONB antes y después
de implementar índices especializados.

## 2. Entorno de pruebas

- Motor de base de datos: PostgreSQL 16.16.
- Ejecución: contenedor Docker.
- Base de datos: unefa_bss.
- Registros de transacciones: 50.000.
- Abonados de prueba: 1.000.
- Planes de prueba: 3.

## 3. Normalización BCNF

Se diseñó un esquema relacional compuesto por cuatro tablas:

- abonados_bcnf: almacena la información de los abonados.
- catalogo_planes_bcnf: almacena los planes y sus características.
- transacciones_bss: registra las operaciones de facturación.
- outbox_events: almacena eventos pendientes de publicación.

La separación evita almacenar repetidamente los datos de abonados
y planes en cada transacción.

Las dependencias funcionales principales son:

- abonado_id -> documento, nombre, email, saldo_centavos.
- plan_id -> codigo_plan, nombre_plan, precio_centavos, moneda.
- transaccion_id -> abonado_id, plan_id, idempotency_key,
  tipo, estado, monto_centavos, metadata_jsonb, created_at.

Cada entidad mantiene sus atributos en su propia relación,
utilizando claves primarias y foráneas para mantener la integridad.

## 4. Generación de datos

Se utilizó la función generate_series() de PostgreSQL para generar
50.000 transacciones de prueba.

Resultado obtenido:

    INSERT 0 50000

Verificación:

    total_transacciones
    -------------------
    50000

Las transacciones contienen metadatos JSONB, incluyendo información
de antenas 5G y estado de roaming.

## 5. Demostración de MVCC

Se realizó una consulta antes y después de actualizar el saldo
de un abonado.

### Resultado antes del UPDATE

    ctid   | xmin | xmax | saldo_centavos
    -------+------+------+----------------
    (12,21) | 749  | 756  | 100100

### Resultado después del UPDATE

    ctid   | xmin | xmax | saldo_centavos
    --------+------+------+----------------
    (12,22) | 760  | 0    | 100200

### Análisis

Se observa que el identificador físico ctid cambió de (12,21)
a (12,22), mientras que xmin también cambió.

Esto demuestra que PostgreSQL generó una nueva versión física
de la tupla al ejecutar el UPDATE.


El campo xmin identifica la transacción que insertó la versión de la tupla. El campo xmax contiene información sobre una posible eliminación, actualización o bloqueo de la tupla.

En esta prueba, el cambio de ctid de (12,21) a (12,22), junto con el cambio de xmin de 749 a 760, demuestra que PostgreSQL generó una nueva versión física de la fila después del UPDATE.

El campo xmax debe interpretarse considerando el estado de la transacción y la visibilidad MVCC; no siempre representa directamente una eliminación confirmada.


Este comportamiento corresponde al mecanismo MVCC
(Multi-Version Concurrency Control), que permite gestionar
diferentes versiones de los registros para mantener la
consistencia y concurrencia de las operaciones.

## 6. Análisis de consulta JSONB antes del índice GIN

Se ejecutó la siguiente consulta:

    EXPLAIN (ANALYZE, BUFFERS)
    SELECT transaccion_id, abonado_id, monto_centavos
    FROM transacciones_bss
    WHERE metadata_jsonb @>
    '{"antena_5g":"CCS-NORTE-01","roaming":true}';

### Resultado

- Tipo de exploración: Seq Scan.
- Filas encontradas: 50.
- Filas descartadas: 49.950.
- Bloques compartidos: 962.
- Tiempo de ejecución: 13.065 ms.

### Análisis

PostgreSQL realizó un recorrido secuencial de la tabla,
evaluando los metadatos JSONB de las 50.000 transacciones.

Este procedimiento resulta costoso cuando la tabla contiene
muchos registros y la consulta solamente necesita una pequeña
cantidad de ellos.

## 7. Creación de índices

Se implementaron tres índices especializados.

### Índice GIN

    CREATE INDEX idx_tx_metadata_gin
    ON transacciones_bss
    USING GIN (metadata_jsonb jsonb_path_ops);

Se utiliza para optimizar búsquedas y operaciones de
contención dentro de documentos JSONB.

### Índice BRIN

    CREATE INDEX idx_tx_created_brin
    ON transacciones_bss
    USING BRIN (created_at);

Se utiliza para optimizar búsquedas sobre columnas cuyos
valores mantienen una correlación con el orden físico
de almacenamiento, como las fechas de creación.

### Índice B-Tree

    CREATE INDEX idx_tx_abonado_created_btree
    ON transacciones_bss (abonado_id, created_at);

Permite optimizar consultas que filtran por abonado
y utilizan también la fecha de creación.

## 8. Análisis de consulta JSONB después del índice GIN

Se ejecutó nuevamente la misma consulta después de crear
el índice GIN y actualizar las estadísticas.

### Resultado

- Tipo de exploración: Bitmap Index Scan.
- Acceso a la tabla: Bitmap Heap Scan.
- Filas encontradas: 50.
- Bloques del índice: 3.
- Bloques de la tabla: 50.
- Bloques compartidos totales: 53.
- Tiempo de ejecución: 0.164 ms.

### Análisis

PostgreSQL utilizó automáticamente el índice GIN para localizar
las transacciones que cumplían las condiciones JSONB.

El Bitmap Index Scan identificó las ubicaciones de los registros
coincidentes y el Bitmap Heap Scan accedió posteriormente
a las páginas de la tabla necesarias para recuperar los datos.

Esto evitó recorrer secuencialmente los 50.000 registros.

## 9. Comparación de rendimiento

| Indicador | Sin GIN | Con GIN |
|---|---:|---:|
| Tipo de exploración | Seq Scan | Bitmap Index Scan |
| Acceso a tabla | Secuencial | Bitmap Heap Scan |
| Filas encontradas | 50 | 50 |
| Bloques compartidos | 962 | 53 |
| Tiempo de ejecución | 13.065 ms | 0.164 ms |

La reducción aproximada del tiempo de ejecución fue del 98,74 %.

La consulta con el índice GIN fue aproximadamente 79,7 veces
más rápida en esta ejecución.

Los resultados corresponden a las mediciones reales obtenidas
mediante EXPLAIN (ANALYZE, BUFFERS) en PostgreSQL 16.16.

## 10. Conclusiones

1. Se implementó un esquema relacional normalizado para separar
   la información de abonados, planes y transacciones.

2. Se generaron correctamente 50.000 registros de prueba
   utilizando generate_series().

3. Se comprobó el funcionamiento de MVCC mediante la observación
   de los valores ctid, xmin y xmax antes y después de un UPDATE.

4. Se demostró que una consulta JSONB puede beneficiarse
   considerablemente de un índice GIN.

5. Se implementaron índices GIN, BRIN y B-Tree para atender
   diferentes necesidades de consulta.

6. Se comprobó que EXPLAIN (ANALYZE, BUFFERS) permite evaluar
   los planes de ejecución, el uso de bloques y los tiempos
   reales de las consultas.

En conclusión, el uso adecuado de la normalización, MVCC
e índices especializados permite mejorar la organización,
integridad y rendimiento de una base de datos PostgreSQL.
