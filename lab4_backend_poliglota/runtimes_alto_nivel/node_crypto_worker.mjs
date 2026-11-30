import { Worker, isMainThread, parentPort, workerData } from 'node:worker_threads';
import { pbkdf2Sync, randomBytes } from 'node:crypto';
import { performance } from 'node:perf_hooks';

const ITERATIONS = 120_000;
if (isMainThread) {
  const inicio = performance.now();
  let latidos = 0;
  const heartbeat = setInterval(() => { latidos++; process.stdout.write('.'); }, 100);
  const tareas = Array.from({ length: 4 }, (_, i) => new Promise((resolve, reject) => {
    const worker = new Worker(new URL(import.meta.url), { workerData: { id: i + 1, password: `clave-${i + 1}`, salt: randomBytes(16).toString('hex') } });
    worker.once('message', resolve); worker.once('error', reject);
    worker.once('exit', code => { if (code !== 0) reject(new Error(`Worker terminó con código ${code}`)); });
  }));
  try {
    const resultados = await Promise.all(tareas); clearInterval(heartbeat);
    console.log('\n=== RESULTADOS NODE.JS WORKER THREADS ===');
    for (const r of resultados) console.log(`Worker ${r.id} | SHA-256 derivado: ${r.hash.slice(0,24)}... | ${r.elapsedMs.toFixed(2)} ms`);
    console.log(`Latidos del Event Loop: ${latidos}`);
    console.log(`Tiempo total: ${(performance.now() - inicio).toFixed(2)} ms`);
  } catch (error) { clearInterval(heartbeat); console.error(error); process.exitCode = 1; }
} else {
  const inicio = performance.now();
  // El cálculo síncrono bloquea este Worker, no el hilo principal/Event Loop.
  const key = pbkdf2Sync(workerData.password, workerData.salt, ITERATIONS, 32, 'sha256');
  parentPort.postMessage({ id: workerData.id, hash: key.toString('hex'), elapsedMs: performance.now() - inicio });
}
