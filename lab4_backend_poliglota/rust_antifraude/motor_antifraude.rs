use std::sync::{Arc, Mutex};
use std::thread;

// Referencias a slices del lote original: no se clonan Strings en el Heap.
#[derive(Debug)]
struct AlertaFraude<'a> {
    id_tx: &'a str,
    msisdn: &'a str,
    motivo: &'a str,
    monto_centavos: u64,
}

#[derive(Debug, Default)]
struct EstadisticasRiesgo { total: u64, riesgo_alto: u64, riesgo_bajo: u64, monto_sospechoso: u64 }

fn parsear_lote<'a>(entrada: &'a str) -> Vec<AlertaFraude<'a>> {
    entrada.lines().filter_map(|linea| {
        let mut c = linea.splitn(4, '|');
        Some(AlertaFraude { id_tx: c.next()?, msisdn: c.next()?, motivo: c.next()?, monto_centavos: c.next()?.parse().ok()? })
    }).collect()
}

fn auditar_lote(alertas: &[AlertaFraude<'_>], compartidas: &Arc<Mutex<EstadisticasRiesgo>>) {
    let mut local = EstadisticasRiesgo::default();
    for a in alertas {
        let motivo = a.motivo.to_ascii_lowercase();
        let alto = a.monto_centavos >= 500_000 || motivo.contains("duplicada") || motivo.contains("sospechosa");
        local.total += 1;
        if alto {
            local.riesgo_alto += 1; local.monto_sospechoso += a.monto_centavos;
            println!("[ALERTA] TX={} MSISDN={} motivo={} monto={} centavos", a.id_tx, a.msisdn, a.motivo, a.monto_centavos);
        } else {
            local.riesgo_bajo += 1;
            println!("[OK] TX={} MSISDN={} motivo={} monto={} centavos", a.id_tx, a.msisdn, a.motivo, a.monto_centavos);
        }
    }
    let mut global = compartidas.lock().expect("Mutex envenenado");
    global.total += local.total; global.riesgo_alto += local.riesgo_alto;
    global.riesgo_bajo += local.riesgo_bajo; global.monto_sospechoso += local.monto_sospechoso;
}

fn main() {
    let entrada = "TX-1001|04141234567|compra_regular|12500\nTX-1002|04149876543|compra_sospechosa|750000\nTX-1003|04145551212|compra_regular|22000\nTX-1004|04143334444|compra_duplicada|90000\nTX-1005|04147778899|compra_regular|45000\nTX-1006|04140001122|compra_regular|620000\nTX-1007|04146667777|compra_regular|31000\nTX-1008|04142223333|compra_regular|18000";
    let alertas = parsear_lote(entrada);
    let estadisticas = Arc::new(Mutex::new(EstadisticasRiesgo::default()));
    let hilos = 4usize;
    let tamano = (alertas.len() + hilos - 1) / hilos;
    thread::scope(|scope| {
        for lote in alertas.chunks(tamano.max(1)) {
            let compartidas = Arc::clone(&estadisticas);
            scope.spawn(move || auditar_lote(lote, &compartidas));
        }
    });
    let e = estadisticas.lock().expect("Mutex envenenado");
    println!("\n=== ESTADÍSTICAS FINALES ===\nTransacciones auditadas: {}\nRiesgo alto: {}\nRiesgo bajo: {}\nMonto sospechoso: {} centavos", e.total, e.riesgo_alto, e.riesgo_bajo, e.monto_sospechoso);
}
