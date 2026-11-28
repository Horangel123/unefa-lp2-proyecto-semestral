
package main

import (
    "fmt"
    "time"
)



type Sesion5G struct {
    IMSI       uint64
    TipoRed    string
    Roaming    bool
    CeldaID    uint32
    CodigoEstado string
}

func CrearEnStackPorValor() Sesion5G {
    s := Sesion5G{
        IMSI:         123456789012345678,
        TipoRed:      "5G",
        Roaming:      false,
        CeldaID:      1024,
        CodigoEstado: "ACTIVA",
    }

    return s
}

func CrearConEscapeAlHeap() *Sesion5G {
    s := Sesion5G{
        IMSI:         987654321098765432,
        TipoRed:      "5G",
        Roaming:      true,
        CeldaID:      2048,
        CodigoEstado: "ROAMING",
    }
	    return &s
}

	func main() {
    fmt.Println("======================================")
    fmt.Println("       ANALIZADOR DE ESCAPE GO")
    fmt.Println("======================================")

    fmt.Println("\n--- CREACION POR VALOR ---")

    sesionStack := CrearEnStackPorValor()

    fmt.Printf("IMSI: %d\n", sesionStack.IMSI)
    fmt.Printf("Tipo de red: %s\n", sesionStack.TipoRed)
    fmt.Printf("Direccion: %p\n", &sesionStack)

    fmt.Println("\n--- CREACION CON PUNTERO ---")

    sesionHeap := CrearConEscapeAlHeap()

    fmt.Printf("IMSI: %d\n", sesionHeap.IMSI)
    fmt.Printf("Tipo de red: %s\n", sesionHeap.TipoRed)
    fmt.Printf("Direccion: %p\n", sesionHeap)

	ejecutarBenchmark()
}

func buscarLineal(abonados []Sesion5G, imsi uint64) (Sesion5G, bool) {
	    for _, abonado := range abonados {
        if abonado.IMSI == imsi {
            return abonado, true
        }
    }

    return Sesion5G{}, false
}

func buscarHash(abonados map[uint64]Sesion5G, imsi uint64) (Sesion5G, bool) {
    abonado, encontrado := abonados[imsi]

    return abonado, encontrado
}

func generarAbonados(cantidad int) ([]Sesion5G, map[uint64]Sesion5G) {
    abonados := make([]Sesion5G, cantidad)
    mapaAbonados := make(map[uint64]Sesion5G, cantidad)

    for i := 0; i < cantidad; i++ {
        imsi := uint64(100000000000000000 + i)

        abonado := Sesion5G{
            IMSI:         imsi,
            TipoRed:      "5G",
            Roaming:      false,
            CeldaID:      uint32(i + 1),
            CodigoEstado: "ACTIVA",
        }

        abonados[i] = abonado
        mapaAbonados[imsi] = abonado
    }

    return abonados, mapaAbonados
}

func generarConsultas(cantidad int) []uint64 {
    consultas := make([]uint64, cantidad)

    for i := 0; i < cantidad; i++ {
        indice := i * 97
        consultas[i] = uint64(100000000000000000 + indice)
    }

    return consultas
}

func ejecutarBenchmark() {
    const cantidadAbonados = 100000
    const cantidadConsultas = 1000

    abonados, mapaAbonados := generarAbonados(cantidadAbonados)
    consultas := generarConsultas(cantidadConsultas)

    fmt.Println("\n======================================")
    fmt.Println("       BENCHMARK DE BUSQUEDAS")
    fmt.Println("======================================")

    // BUSQUEDA LINEAL O(n)

    encontradosLineal := 0

    inicioLineal := time.Now()

    for _, imsi := range consultas {
        _, encontrado := buscarLineal(abonados, imsi)

        if encontrado {
            encontradosLineal++
        }
    }

    tiempoLineal := time.Since(inicioLineal).Microseconds()

    // BUSQUEDA HASH O(1)

    encontradosHash := 0

    inicioHash := time.Now()

    for _, imsi := range consultas {
        _, encontrado := buscarHash(mapaAbonados, imsi)

        if encontrado {
            encontradosHash++
        }
    }

    tiempoHash := time.Since(inicioHash).Microseconds()

    fmt.Println("\n--- RESULTADOS ---")

    fmt.Printf("Abonados: %d\n", cantidadAbonados)
    fmt.Printf("Consultas: %d\n", cantidadConsultas)

    fmt.Printf("\nBusqueda lineal O(n):\n")
    fmt.Printf("Encontrados: %d\n", encontradosLineal)
    fmt.Printf("Tiempo: %d microsegundos\n", tiempoLineal)

    fmt.Printf("\nBusqueda Hash O(1):\n")
    fmt.Printf("Encontrados: %d\n", encontradosHash)
    fmt.Printf("Tiempo: %d microsegundos\n", tiempoHash)
}