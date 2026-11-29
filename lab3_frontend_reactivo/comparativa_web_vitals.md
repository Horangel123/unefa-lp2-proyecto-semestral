# Auditoría comparativa: React 19 / Next.js 15 vs. Svelte 5 Runes

## 1. Objetivo

Comparar dos implementaciones del mismo panel de monitoreo de telemetría de celdas 5G. Ambas muestran el mismo conjunto de datos, calculan la latencia promedio, cuentan las celdas críticas (latencia mayor a 50 ms) y permiten inyectar ráfagas de seis registros.

La ventana deslizante conserva como máximo 20 registros. Cuando se agregan nuevos paquetes y se supera ese límite, se descartan los más antiguos.

## 2. Presupuesto matemático de cuadro (frame budget)

El presupuesto de cuadro es el tiempo máximo disponible para producir cada fotograma y mantener una interfaz fluida.

La fórmula es:

\[
T_{cuadro} = \frac{1000\text{ ms}}{\text{frecuencia en Hz}}
\]

**A 60 Hz:**

\[
T_{cuadro} = \frac{1000}{60} = 16.67\text{ ms}
\]

**A 120 Hz:**

\[
T_{cuadro} = \frac{1000}{120} = 8.33\text{ ms}
\]

| Frecuencia | Presupuesto por cuadro |
|---|---:|
| 60 Hz | 16.67 ms |
| 120 Hz | 8.33 ms |

Si el trabajo de JavaScript, cálculo de estilos, layout y pintura excede ese presupuesto, el navegador puede perder cuadros y la interacción se percibe menos fluida. El tiempo medido por los botones de este ejercicio es el tiempo aproximado desde que se inicia la actualización hasta que el DOM refleja el cambio; no representa por sí solo todo el trabajo de renderizado del navegador.

## 3. Comparación de arquitecturas

| Criterio | React 19 / Next.js 15 | Svelte 5 Runes |
|---|---|---|
| Modelo de actualización | Estado y reconciliación mediante Virtual DOM. | Reactividad fina mediante señales/estado compilado. |
| Estado | `useState` almacena el arreglo de paquetes. | `$state` declara el arreglo reactivo. |
| Cálculos derivados | `useMemo` memoriza promedio y celdas críticas según cambie `packets`. | `$derived.by()` recalcula las métricas cuando cambian las dependencias leídas. |
| Actualización de interfaz | React renderiza el componente y reconcilia el árbol para aplicar cambios al DOM. | El compilador genera operaciones que actualizan los nodos dependientes. |
| Complejidad conceptual | El diff del árbol puede crecer con el tamaño de la parte comparada: comúnmente se describe como O(N) en el tamaño del árbol relevante. | La propagación se dirige a las dependencias afectadas; puede aproximarse a O(1) para localizar/activar una dependencia, pero el costo total depende de cuántas dependencias y nodos deban actualizarse: O(K). |
| Bundle JavaScript | Incluye el runtime de React y el código de la aplicación; Next.js puede dividirlo por rutas y componentes. | Normalmente evita enviar un runtime de Virtual DOM y genera JavaScript específico del componente. El tamaño real depende de dependencias y configuración. |
| Hidratación | Next.js hidrata los componentes de cliente para hacerlos interactivos. | En SvelteKit, la hidratación/reactividad depende de la configuración de la aplicación; el componente se compila a operaciones directas. |
| Medición de actualización | `useLayoutEffect` mide después del commit del DOM de React. | `tick()` permite esperar a que Svelte aplique el cambio al DOM. |

**Nota sobre O(1):** no es correcto afirmar que toda actualización de Svelte cuesta siempre O(1). Una escritura de estado puede tener un costo pequeño, pero si muchas expresiones o nodos dependen de ese estado, todos los afectados deben actualizarse. Por eso la notación O(K), donde K es el número de dependencias/nodos afectados, es una descripción más prudente del costo total.

## 4. Bundle JS, hidratación e INP

Estos valores no deben inventarse: dependen de las versiones instaladas, el modo de compilación, las dependencias, el equipo y el navegador. Para completar la auditoría con datos reales:

1. Ejecutar ambas aplicaciones en modo producción.
2. Medir el JavaScript transferido (gzip o Brotli) desde la pestaña **Network** del navegador, filtrando por JS.
3. Medir la hidratación con herramientas de rendimiento del navegador y, en Next.js, revisar el trabajo de los componentes cliente.
4. Medir INP con Chrome DevTools o PageSpeed Insights usando interacciones reales y repetibles. INP es una métrica de experiencia de interacción, no el mismo valor que el tiempo registrado por el botón.
5. Repetir varias veces con el mismo navegador, equipo, tamaño de ventana y cantidad de registros; reportar promedio y variabilidad.

| Métrica | Next.js / React 19 | Svelte 5 |
|---|---|---|
| Bundle JS (transferido) | Registrar medición real de producción. | Registrar medición real de producción. |
| Tiempo de hidratación | Registrar medición real. | Registrar medición real según configuración de SvelteKit. |
| INP | Medir con interacciones reales. | Medir con las mismas interacciones. |
| Tiempo de actualización del ejercicio | Lo muestra el panel tras inyectar la ráfaga. | Lo muestra el panel tras inyectar la ráfaga. |

## 5. Conclusión

React 19 utiliza un modelo basado en componentes, estado y reconciliación del Virtual DOM. Su ecosistema y las herramientas de Next.js facilitan construir aplicaciones grandes y organizar la carga por rutas.

Svelte 5 utiliza Runes y compilación AOT para generar actualizaciones reactivas dirigidas a las dependencias que cambian, evitando el diff de un Virtual DOM. Esto puede reducir trabajo de actualización y código de runtime, aunque el resultado debe comprobarse con mediciones reales.

No se puede declarar un ganador únicamente por la arquitectura. La comparación válida debe considerar bundle, hidratación, INP y pruebas repetibles en las mismas condiciones.

## 6. Cómo ejecutar

- **React / Next.js:** colocar `TelemetryPanelClient.tsx` dentro de la ruta o página del proyecto Next.js y renderizarlo desde una página. El archivo ya contiene `"use client"` y sus estilos.
- **Svelte:** colocar `+page.svelte` en una ruta del proyecto SvelteKit, por ejemplo `src/routes/+page.svelte`.
- Los dos proyectos deben usar versiones compatibles con Next.js 15 + React 19 y Svelte 5, respectivamente.
