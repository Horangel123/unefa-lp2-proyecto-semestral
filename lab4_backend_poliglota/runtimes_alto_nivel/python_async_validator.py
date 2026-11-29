"""Validador concurrente de transacciones para Python 3.12+."""
from __future__ import annotations
import asyncio
from dataclasses import dataclass
from typing import Final

@dataclass(slots=True, frozen=True)
class Transaccion:
    id_tx: str
    cliente: str
    monto_centavos: int
    pais: str
    intentos: int = 1

@dataclass(slots=True, frozen=True)
class ResultadoValidacion:
    id_tx: str
    aprobada: bool
    motivo: str

LIMITE_MONTO: Final[int] = 500_000
MAX_CONCURRENCIA: Final[int] = 4

async def validar_transaccion(tx: Transaccion, semaforo: asyncio.Semaphore) -> ResultadoValidacion:
    async with semaforo:
        await asyncio.sleep(0.15)  # Simula una consulta externa no bloqueante.
        if tx.monto_centavos <= 0:
            return ResultadoValidacion(tx.id_tx, False, "El monto debe ser positivo")
        if tx.monto_centavos >= LIMITE_MONTO:
            return ResultadoValidacion(tx.id_tx, False, "Monto requiere revisión manual")
        if tx.intentos > 3:
            return ResultadoValidacion(tx.id_tx, False, "Demasiados intentos")
        if tx.pais.upper() not in {"VE", "US", "CO", "ES"}:
            return ResultadoValidacion(tx.id_tx, False, "País no permitido")
        return ResultadoValidacion(tx.id_tx, True, "Transacción validada")

async def validar_lote(transacciones: list[Transaccion]) -> list[ResultadoValidacion]:
    semaforo = asyncio.Semaphore(MAX_CONCURRENCIA)
    tareas = [validar_transaccion(tx, semaforo) for tx in transacciones]
    return list(await asyncio.gather(*tareas))

async def main() -> None:
    lote = [
        Transaccion("PY-001", "CLI-01", 12500, "VE"),
        Transaccion("PY-002", "CLI-02", 750000, "VE"),
        Transaccion("PY-003", "CLI-03", 0, "US"),
        Transaccion("PY-004", "CLI-04", 9900, "CO"),
        Transaccion("PY-005", "CLI-05", 45000, "XX"),
        Transaccion("PY-006", "CLI-06", 25000, "US", intentos=5),
        Transaccion("PY-007", "CLI-07", 78000, "ES"),
        Transaccion("PY-008", "CLI-08", 15000, "VE"),
    ]
    print("=== VALIDADOR ASÍNCRONO DE TRANSACCIONES ===")
    resultados = await validar_lote(lote)
    aprobadas = 0
    for r in resultados:
        estado = "APROBADA" if r.aprobada else "RECHAZADA"
        aprobadas += int(r.aprobada)
        print(f"{r.id_tx} | {estado} | {r.motivo}")
    print(f"\nTotal: {len(resultados)} | Aprobadas: {aprobadas} | Rechazadas: {len(resultados)-aprobadas}")

if __name__ == "__main__":
    asyncio.run(main())
