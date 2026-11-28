
#include <stdio.h>
#include <stdint.h>
#include <stdlib.h>
#include <stddef.h>


typedef struct {
    char tipo_red;
    uint64_t imsi_abonado;
    char bandera_roaming;
    uint32_t celda_id;
    char codigo_estado;
    uint16_t puerto_origen;
} CDR_Desalineado;

typedef struct {
    uint64_t imsi_abonado;
    uint32_t celda_id;
    uint16_t puerto_origen;
    char tipo_red;
    char bandera_roaming;
    char codigo_estado;
} CDR_Optimizado;


CDR_Desalineado registro_global = {
    '5', 123456789012345678ULL, 'S', 1024, 'A', 8080
};


void mostrar_direccion(const char *nombre, const void *direccion) {
    printf("%-25s: %p\n", nombre, direccion);
}


int main(void) {

    printf("============================================\n");
    printf("       ANALIZADOR DE MEMORIA CDR 5G\n");
    printf("============================================\n\n");


    CDR_Optimizado registro_local = {
        123456789012345678ULL, 1024, 8080, '5', 'S', 'A'
    };

    CDR_Desalineado *registro_heap =
        malloc(sizeof(CDR_Desalineado));

    if (registro_heap == NULL) {
        printf("Error: no se pudo reservar memoria.\n");
        return 1;
    }


    printf("\n--- DIRECCIONES DE MEMORIA ---\n");

    mostrar_direccion("Seccion .data (global)", &registro_global);
    mostrar_direccion("Stack (variable local)", &registro_local);
    mostrar_direccion("Heap (memoria dinamica)", registro_heap);


    printf("\n--- TAMANO DE LAS ESTRUCTURAS ---\n");

    printf("Estructura desalineada: %zu bytes\n",
           sizeof(CDR_Desalineado));

    printf("Estructura optimizada:  %zu bytes\n",
           sizeof(CDR_Optimizado));


    printf("\n--- OFFSETS: ESTRUCTURA DESALINEADA ---\n");

    printf("tipo_red:        %zu bytes\n",
           offsetof(CDR_Desalineado, tipo_red));

    printf("imsi_abonado:    %zu bytes\n",
           offsetof(CDR_Desalineado, imsi_abonado));

    printf("bandera_roaming: %zu bytes\n",
           offsetof(CDR_Desalineado, bandera_roaming));

    printf("celda_id:        %zu bytes\n",
           offsetof(CDR_Desalineado, celda_id));

    printf("codigo_estado:   %zu bytes\n",
           offsetof(CDR_Desalineado, codigo_estado));

    printf("puerto_origen:   %zu bytes\n",
           offsetof(CDR_Desalineado, puerto_origen));

    printf("\n--- OFFSETS: ESTRUCTURA OPTIMIZADA ---\n");

    printf("imsi_abonado:    %zu bytes\n",
           offsetof(CDR_Optimizado, imsi_abonado));

    printf("celda_id:        %zu bytes\n",
           offsetof(CDR_Optimizado, celda_id));

    printf("puerto_origen:   %zu bytes\n",
           offsetof(CDR_Optimizado, puerto_origen));

    printf("tipo_red:        %zu bytes\n",
           offsetof(CDR_Optimizado, tipo_red));

    printf("bandera_roaming: %zu bytes\n",
           offsetof(CDR_Optimizado, bandera_roaming));

    printf("codigo_estado:   %zu bytes\n",
           offsetof(CDR_Optimizado, codigo_estado));



    printf("\n--- ANALISIS DE AHORRO DE RAM ---\n");

    size_t registros = 10000000;

    size_t memoria_desalineada =
        sizeof(CDR_Desalineado) * registros;

    size_t memoria_optimizada =
        sizeof(CDR_Optimizado) * registros;

    size_t ahorro = 0;

    if (memoria_desalineada > memoria_optimizada) {
        ahorro = memoria_desalineada - memoria_optimizada;
    }

    printf("Registros analizados: %zu\n", registros);

    printf("Memoria desalineada: %zu bytes\n",
           memoria_desalineada);

    printf("Memoria optimizada:  %zu bytes\n",
           memoria_optimizada);

    printf("Ahorro de RAM:       %zu bytes\n", ahorro);

    printf("Ahorro en MB:        %.2f MB\n",
           ahorro / (1024.0 * 1024.0));

           double porcentaje_ahorro = 0.0;

            if (memoria_desalineada > 0) {
                porcentaje_ahorro =
                    (double)ahorro / memoria_desalineada * 100.0;
            }

            printf("Porcentaje de ahorro: %.2f%%\n",
                porcentaje_ahorro);


    printf("\n--- ANALISIS DE CACHE L1 ---\n");

    const size_t linea_cache = 64;

    printf("Linea de cache L1: %zu bytes\n", linea_cache);

    printf("Registros desalineados por linea: %zu\n",
           linea_cache / sizeof(CDR_Desalineado));

    printf("Registros optimizados por linea:  %zu\n",
           linea_cache / sizeof(CDR_Optimizado));

    printf("Espacio restante (desalineada): %zu bytes\n",
       linea_cache % sizeof(CDR_Desalineado));

    printf("Espacio restante (optimizada):  %zu bytes\n",
        linea_cache % sizeof(CDR_Optimizado));


    free(registro_heap);
    printf("\nMemoria dinamica liberada correctamente.\n");



    return 0;
}


