package main

import (
	"fmt"
	"log"

	"unefa-lp2/lab2_arquitectura_hexagonal/internal/adapters"
	"unefa-lp2/lab2_arquitectura_hexagonal/internal/application"
	"unefa-lp2/lab2_arquitectura_hexagonal/internal/ports"
)

func main() {
	fmt.Println("==============================================")
	fmt.Println("       SISTEMA DE RECARGAS TELEFONICAS")
	fmt.Println("          ARQUITECTURA HEXAGONAL")
	fmt.Println("==============================================")

	// 1. Crear el adaptador de memoria.
	memoria := adapters.NuevoMemoryAdapter()

	// 2. Verificar que implementa las interfaces necesarias.
	var repositorio ports.RepositorioTransacciones = memoria
	var pasarela ports.PasarelaPagoBancaria = memoria
	var auditoria ports.NotificadorAuditoria = memoria

	// 3. Construir el servicio de aplicacion.
	servicio := application.NuevoServicioRecarga(
		repositorio,
		pasarela,
		auditoria,
	)

	fmt.Println("\n--- PRUEBA 1: RECARGA EXITOSA ---")

	transaccion, err := servicio.EjecutarRecarga(
		"TXN-001",
		"550e8400-e29b-41d4-a716-446655440000",
		"+584121234567",
		5000,
	)

	if err != nil {
		log.Fatalf("Error en la recarga: %v", err)
	}

	fmt.Printf("ID: %s\n", transaccion.ID)
	fmt.Printf("Telefono: %s\n", transaccion.MSISDN)
	fmt.Printf("Monto: %d centavos\n", transaccion.MontoCentavos)
	fmt.Printf("Estado: %s\n", transaccion.Estado)

	fmt.Println("\n--- PRUEBA 2: TELEFONO E.164 INVALIDO ---")

	_, err = servicio.EjecutarRecarga(
		"TXN-002",
		"550e8400-e29b-41d4-a716-446655440001",
		"04121234567",
		5000,
	)

	if err != nil {
		fmt.Printf("Validacion rechazada correctamente: %v\n", err)
	} else {
		log.Fatal("Error: se acepto un numero telefonico invalido")
	}

	fmt.Println("\n--- PRUEBA 3: IDEMPOTENCIA ---")

	fmt.Println("Enviando tres reintentos con la misma clave...")

	for intento := 1; intento <= 3; intento++ {
		reintento, err := servicio.EjecutarRecarga(
			"TXN-001",
			"550e8400-e29b-41d4-a716-446655440000",
			"+584121234567",
			5000,
		)

		if err != nil {
			log.Fatalf("Error en el reintento %d: %v", intento, err)
		}

		fmt.Printf(
			"Reintento %d: transaccion %s - Estado %s\n",
			intento,
			reintento.ID,
			reintento.Estado,
		)
	}

	fmt.Println("\n--- RESULTADOS DE VERIFICACION ---")

	fmt.Printf("Debitos bancarios realizados: %d\n",
		memoria.CantidadDebitos())

	fmt.Printf("Eventos de auditoria registrados: %d\n",
		memoria.CantidadEventosAuditoria())

	if memoria.CantidadDebitos() == 1 {
		fmt.Println("OK: la idempotencia evito los debitos duplicados.")
	} else {
		log.Fatal("ERROR: cantidad inesperada de debitos.")
	}

	if memoria.CantidadEventosAuditoria() == 1 {
		fmt.Println("OK: los eventos de auditoria fueron registrados.")
	} else {
		log.Fatal("ERROR: cantidad inesperada de eventos de auditoria.")
	}

	fmt.Println("\n==============================================")
	fmt.Println("       PRUEBAS COMPLETADAS CORRECTAMENTE")
	fmt.Println("==============================================")
}
