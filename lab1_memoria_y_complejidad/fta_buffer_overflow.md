
# Análisis de Fallas: Desbordamiento de Pila y Corrupción del Registro RIP

## 1. Introducción

El desbordamiento de pila (*Stack Buffer Overflow*) es una vulnerabilidad que ocurre cuando un programa intenta almacenar más información de la que cabe en un espacio de memoria reservado para un búfer.

Cuando esto sucede, los datos pueden sobrescribir posiciones de memoria adyacentes y alterar información importante del programa, incluyendo potencialmente la dirección de retorno de una función.

En arquitecturas x86-64, esta dirección de retorno puede afectar el registro RIP (*Instruction Pointer*), que indica la siguiente instrucción que debe ejecutar el procesador.

El objetivo de este análisis es identificar las causas de esta vulnerabilidad mediante un diagrama de Ishikawa y un análisis de árbol de fallas (FTA).

## 2. Escenario de falla

Se considera una aplicación que recibe datos externos y los copia en un búfer de tamaño fijo ubicado en la pila.

Si el programa no verifica la longitud de los datos recibidos, puede escribir fuera de los límites del búfer.

Esto puede provocar:

- Sobrescritura de variables locales.
- Corrupción de información almacenada en la pila.
- Alteración de la dirección de retorno de una función.
- Corrupción del registro RIP al intentar continuar la ejecución.
- Terminación inesperada del programa o ejecución de un flujo no autorizado.

**Nota técnica:** La ubicación de la dirección de retorno respecto al búfer depende de la arquitectura, el compilador, la ABI y la organización de la pila. Por tanto, no todos los desbordamientos provocan necesariamente una corrupción del RIP.

## 3. Diagrama de Ishikawa (Causa-Efecto)

El diagrama de Ishikawa permite identificar y clasificar las causas que pueden contribuir a un desbordamiento de pila.

### Diagrama

```mermaid
flowchart LR
    A["PERSONAS"] --> F["DESBORDAMIENTO DE PILA<br/>Y POSIBLE CORRUPCIÓN DEL RIP"]
    B["PROCESOS Y DISEÑO"] --> F
    C["CÓDIGO"] --> F
    D["PRUEBAS"] --> F
    E["CONFIGURACIÓN"] --> F

    A1["Falta de capacitación"] --> A
    A2["Revisión de código insuficiente"] --> A

    B1["Requisitos de seguridad incompletos"] --> B
    B2["Diseño sin límites de entrada"] --> B

    C1["Uso de funciones inseguras"] --> C
    C2["Ausencia de validación de longitud"] --> C
    C3["Escritura fuera del búfer"] --> C

    D1["Pruebas insuficientes"] --> D
    D2["Ausencia de pruebas de límites"] --> D
    D3["Falta de fuzzing"] --> D

    E1["Protecciones de pila desactivadas"] --> E
    E2["Configuración insegura del compilador"] --> E
```

### Análisis de las causas

**1. Personas**
- Falta de capacitación sobre administración de memoria.
- Revisión insuficiente del código fuente.
- Desconocimiento de las vulnerabilidades de memoria.

**2. Procesos y diseño**
- Requisitos de seguridad incompletos.
- Diseño de funciones sin límites definidos para los datos de entrada.
- Ausencia de políticas de validación.

**3. Código**
- Uso de funciones como `gets()` o `strcpy()` sin controles adecuados.
- Falta de comprobación del tamaño del búfer.
- Escritura de datos fuera de los límites de memoria reservados.

**4. Pruebas**
- Falta de pruebas con entradas excesivamente grandes.
- Ausencia de pruebas de límites.
- Falta de herramientas de análisis dinámico y fuzzing.

**5. Configuración**
- Protecciones de seguridad desactivadas.
- Compilación sin mecanismos de protección contra desbordamientos.
- Configuración inadecuada del entorno de ejecución.

## 4. Fault Tree Analysis (FTA)

El análisis de árbol de fallas permite representar cómo diferentes condiciones pueden combinarse para producir un evento no deseado.

### Evento superior

**Corrupción del registro RIP debido a un desbordamiento de pila.**

Para que ocurra el escenario analizado, deben coincidir las condiciones necesarias para que una escritura fuera de los límites del búfer alcance y altere la información de retorno.

### Diagrama FTA

```mermaid
flowchart TD
    TOP["EVENTO SUPERIOR:<br/>Corrupción del registro RIP"]

    TOP --> AND1{"AND"}

    AND1 --> OVER["Desbordamiento de un búfer<br/>ubicado en la pila"]
    AND1 --> REACH["La escritura alcanza<br/>la dirección de retorno"]
    AND1 --> NO_BLOCK["La corrupción no es<br/>impedida o detectada"]

    OVER --> OR1{"OR"}

    OR1 --> C1["Entrada superior<br/>a la capacidad del búfer"]
    OR1 --> C2["Copia sin comprobar<br/>la longitud"]
    
    C2 --> OR2{"OR"}
    OR2 --> C3["Uso de funciones<br/>sin límites adecuados"]
    OR2 --> C4["Validación<br/>incorrecta o ausente"]

    REACH --> OR3{"OR"}
    OR3 --> R1["Escritura fuera<br/>del búfer"]
    OR3 --> R2["Organización de memoria<br/>que permite alcanzar<br/>la dirección de retorno"]

    NO_BLOCK --> OR4{"OR"}
    OR4 --> P1["Ausencia de detección<br/>del desbordamiento"]
    OR4 --> P2["Protecciones insuficientes<br/>o no activadas"]
```

### Interpretación de las compuertas lógicas

**Compuerta AND (Y):**

Representa una condición en la que todos los eventos conectados deben ocurrir para producir el evento superior.

En este escenario se consideran necesarias tres condiciones:

1. Debe producirse un desbordamiento del búfer.
2. La escritura debe alcanzar la dirección de retorno.
3. La corrupción no debe ser impedida o detectada antes de afectar la ejecución.

**Compuerta OR (O):**

Representa una condición en la que basta con que ocurra cualquiera de los eventos conectados para activar el evento intermedio.

Por ejemplo, el desbordamiento puede originarse por una entrada excesivamente grande o por una operación de copia que no verifica correctamente la longitud.

## 5. Consecuencias de la vulnerabilidad

Un desbordamiento de pila puede ocasionar diferentes consecuencias:

- **Corrupción de memoria:** modificación accidental de datos almacenados en posiciones adyacentes.
- **Inestabilidad:** fallos inesperados o terminación del programa.
- **Corrupción del flujo de ejecución:** alteración de una dirección de retorno y posible modificación del RIP.
- **Riesgo de seguridad:** en determinadas condiciones, un atacante podría intentar aprovechar la vulnerabilidad para alterar el comportamiento del programa.

## 6. Medidas de prevención y mitigación

Para reducir la posibilidad de que ocurra esta vulnerabilidad se recomienda:

1. Validar la longitud de todos los datos recibidos.
2. Comprobar que ninguna escritura supere la capacidad del búfer.
3. Evitar funciones inseguras como `gets()` y el uso de `strcpy()` sin controles de longitud.
4. Utilizar alternativas con límites, como `fgets()` y `snprintf()`, verificando sus resultados.
5. Aplicar revisiones de código y pruebas de seguridad.
6. Utilizar herramientas como AddressSanitizer y técnicas de fuzzing.
7. Activar protecciones del compilador y del sistema operativo.

### Mecanismos de protección

| Mecanismo | Función |
|---|---|
| Stack Canary | Detecta determinadas alteraciones de la pila antes del retorno de una función. |
| ASLR | Aleatoriza las ubicaciones de memoria. |
| NX / DEP | Impide ejecutar instrucciones desde regiones de memoria marcadas como no ejecutables. |
| PIE | Permite que el ejecutable pueda cargarse en direcciones aleatorias. |
| Fortify Source | Añade comprobaciones de seguridad a determinadas operaciones de memoria. |
| AddressSanitizer | Detecta accesos inválidos a memoria durante las pruebas. |

Estas protecciones deben utilizarse como capas complementarias de seguridad. No sustituyen la validación correcta de los datos ni la programación segura.

## 7. Conclusión

El análisis demuestra que un desbordamiento de pila puede originarse por errores de diseño, programación, validación y pruebas.

Mediante el diagrama de Ishikawa se identificaron las principales categorías de causas, mientras que el Fault Tree Analysis permitió representar las condiciones lógicas que pueden conducir a la corrupción del registro RIP.

La prevención requiere aplicar buenas prácticas de programación, validar los límites de memoria y utilizar mecanismos de protección tanto en el compilador como en el sistema operativo.

En conclusión, la seguridad de la memoria es fundamental para garantizar la estabilidad, integridad y confiabilidad de las aplicaciones.
