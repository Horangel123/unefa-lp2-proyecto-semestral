<script lang="ts">
  import { tick } from "svelte";

  type CellTelemetryDTO = {
    cellId: string;
    latencyMs: number;
    packetLossPct: number;
    throughputMbps: number;
  };

  const MAX_PACKETS = 20;

  let packets = $state<CellTelemetryDTO[]>([
    { cellId: "5G-001", latencyMs: 18, packetLossPct: 0.2, throughputMbps: 940 },
    { cellId: "5G-002", latencyMs: 27, packetLossPct: 0.4, throughputMbps: 870 },
    { cellId: "5G-003", latencyMs: 54, packetLossPct: 1.8, throughputMbps: 710 },
    { cellId: "5G-004", latencyMs: 32, packetLossPct: 0.6, throughputMbps: 825 },
    { cellId: "5G-005", latencyMs: 63, packetLossPct: 2.1, throughputMbps: 650 },
    { cellId: "5G-006", latencyMs: 21, packetLossPct: 0.1, throughputMbps: 980 }
  ]);

  let lastUpdateMs = $state<number | null>(null);

  // Svelte 5 deriva estas métricas a partir del estado reactivo packets.
  let metrics = $derived.by(() => {
    const total = packets.length;
    const averageLatency =
      total === 0
        ? 0
        : packets.reduce((sum, packet) => sum + packet.latencyMs, 0) / total;
    const criticalCells = packets.filter((packet) => packet.latencyMs > 50).length;

    return { averageLatency, criticalCells, totalCells: total };
  });

  function createBurst(): CellTelemetryDTO[] {
    return Array.from({ length: 6 }, () => ({
      cellId: `5G-${String(Math.floor(Math.random() * 900) + 100)}`,
      latencyMs: Math.round(10 + Math.random() * 65),
      packetLossPct: Number((Math.random() * 3).toFixed(2)),
      throughputMbps: Math.round(500 + Math.random() * 500)
    }));
  }

  async function injectBurst() {
    const startedAt = performance.now();

    packets = [...packets, ...createBurst()].slice(-MAX_PACKETS);

    // Espera a que Svelte aplique los cambios al DOM antes de detener el cronómetro.
    await tick();
    lastUpdateMs = performance.now() - startedAt;
  }
</script>

<svelte:head>
  <title>Telemetría 5G | Svelte 5</title>
  <meta name="description" content="Panel reactivo de monitoreo de celdas 5G con Svelte 5 Runes." />
</svelte:head>

<main class="page">
  <section class="panel">
    <header class="header">
      <div>
        <p class="eyebrow">MONITOREO DE RED · SVELTE 5</p>
        <h1>Telemetría de celdas 5G</h1>
        <p class="subtitle">Panel reactivo con Svelte 5 Runes y compilación AOT.</p>
      </div>
      <span class="status"><span></span> Sistema activo</span>
    </header>

    <div class="metrics">
      <article class="metric">
        <span>Latencia promedio</span>
        <strong>{metrics.averageLatency.toFixed(2)} <small>ms</small></strong>
      </article>
      <article class="metric">
        <span>Celdas críticas (&gt; 50 ms)</span>
        <strong class:warning={metrics.criticalCells > 0}>{metrics.criticalCells}</strong>
      </article>
      <article class="metric">
        <span>Paquetes en ventana</span>
        <strong>{metrics.totalCells}<small> / {MAX_PACKETS}</small></strong>
      </article>
      <article class="metric">
        <span>Última actualización</span>
        <strong>
          {lastUpdateMs === null ? "—" : lastUpdateMs.toFixed(2)}
          <small>{lastUpdateMs === null ? "" : " ms"}</small>
        </strong>
      </article>
    </div>

    <div class="table-heading">
      <div>
        <h2>Estado de las celdas</h2>
        <p>Se conserva únicamente la ventana de los últimos {MAX_PACKETS} registros.</p>
      </div>
      <button onclick={injectBurst}>＋ Inyectar ráfaga</button>
    </div>

    <div class="table-wrap">
      <table>
        <thead>
          <tr>
            <th>ID de celda</th>
            <th>Latencia</th>
            <th>Pérdida de paquetes</th>
            <th>Throughput</th>
            <th>Estado</th>
          </tr>
        </thead>
        <tbody>
          {#each packets as packet, index (`${packet.cellId}-${index}`)}
            <tr>
              <td class="cell-id">{packet.cellId}</td>
              <td>{packet.latencyMs} ms</td>
              <td>{packet.packetLossPct.toFixed(2)}%</td>
              <td>{packet.throughputMbps} Mbps</td>
              <td>
                {#if packet.latencyMs > 50}
                  <span class="pill critical">Crítica</span>
                {:else}
                  <span class="pill normal">Normal</span>
                {/if}
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    <p class="footnote">
      La ráfaga agrega 6 registros. La ventana deslizante mantiene como máximo 20.
    </p>
  </section>
</main>

<style>
  :global(*) { box-sizing: border-box; }
  .page { min-height: 100vh; padding: 36px 18px; background: #0b1220; color: #e5edf8; font-family: Arial, sans-serif; }
  .panel { max-width: 1100px; margin: 0 auto; padding: 28px; background: #111c2e; border: 1px solid #26364e; border-radius: 18px; box-shadow: 0 18px 55px #0005; }
  .header, .table-heading { display: flex; justify-content: space-between; align-items: center; gap: 20px; }
  .eyebrow { color: #60a5fa; font-size: 11px; font-weight: 800; letter-spacing: 1.5px; }
  h1 { margin: 8px 0; font-size: clamp(24px, 4vw, 34px); }
  .subtitle, .table-heading p, .footnote { color: #91a4bd; font-size: 13px; }
  .status { white-space: nowrap; color: #a7f3d0; background: #064e3b55; border: 1px solid #047857; border-radius: 30px; padding: 9px 13px; font-size: 12px; }
  .status span { display: inline-block; width: 7px; height: 7px; margin-right: 7px; border-radius: 50%; background: #34d399; }
  .metrics { display: grid; grid-template-columns: repeat(4, 1fr); gap: 12px; margin: 28px 0; }
  .metric { padding: 17px; border-radius: 12px; background: #18263b; border: 1px solid #293b55; }
  .metric span { display: block; color: #9db0c9; font-size: 12px; }
  .metric strong { display: block; margin-top: 10px; font-size: 27px; }
  .metric small { color: #9db0c9; font-size: 13px; font-weight: 400; }
  .warning { color: #fbbf24; }
  h2 { margin: 0 0 5px; font-size: 18px; }
  button { border: 0; border-radius: 9px; padding: 12px 17px; background: #2563eb; color: white; font-weight: 700; cursor: pointer; }
  button:hover { background: #1d4ed8; }
  .table-wrap { overflow-x: auto; margin-top: 16px; }
  table { width: 100%; border-collapse: collapse; min-width: 650px; text-align: left; }
  th { color: #91a4bd; font-size: 11px; text-transform: uppercase; letter-spacing: .6px; }
  th, td { padding: 14px 12px; border-bottom: 1px solid #29384d; font-size: 13px; }
  .cell-id { color: #93c5fd; font-weight: 700; }
  .pill { padding: 5px 9px; border-radius: 20px; font-size: 11px; font-weight: 700; }
  .normal { color: #6ee7b7; background: #065f4633; }
  .critical { color: #fca5a5; background: #991b1b55; }
  .footnote { margin-top: 17px; }
  @media (max-width: 760px) {
    .metrics { grid-template-columns: repeat(2, 1fr); }
    .header, .table-heading { align-items: flex-start; flex-direction: column; }
    .panel { padding: 19px; }
  }
</style>
