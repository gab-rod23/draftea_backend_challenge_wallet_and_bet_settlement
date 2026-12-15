# Arquitectura

Piezas, comunicación y organización del código. Las razones están en los [ADRs](decisions/README.md); datos y eventos, en [data-and-events.md](data-and-events.md).

## 1. Contexto

```mermaid
flowchart LR
    U[Usuario<br/>app móvil o web] -->|apuesta, consulta saldo,<br/>pide retiro| S[Billetera y liquidación<br/>Draftea]
    PSP[Proveedor de pagos] -->|confirma depósitos<br/>a veces duplicados| S
    S -->|ordena retiros| PSP
    OD[Proveedor de cuotas] -->|cuotas, varias por segundo| S
    RS[Proveedor de resultados] -->|resultados por mercado:<br/>duplicados, desordenados, corregidos| S
    S -->|eventos| EQ[Equipos consumidores:<br/>notificaciones, bonos, riesgo,<br/>analítica, regulatorio]
    S -->|archivo inmutable 5 años| REG[Auditoría / regulador]
```

**Fuera del sistema:** registro y KYC, la integración con el proveedor de pagos, el cálculo de cuotas, el frontend y el interior de los sistemas consumidores.

## 2. Contenedores

```mermaid
flowchart TB
    subgraph Entrada
        ALB[Balanceador de carga]
    end
    subgraph Apps["Aplicaciones Go (contenedores Docker)"]
        A1[App 1: apuestas y billetera]
        A2[App 2: liquidación]
        A3[App 3: cuotas y eventos]
    end
    subgraph Datos
        P[(Aurora PostgreSQL<br/>4 particiones)]
        C[(Aurora PostgreSQL<br/>catálogo)]
        R[(Redis<br/>saldo para mostrar)]
        K{{Kafka}}
        S3[(S3 con Object Lock<br/>archivo 5 años)]
    end
    ALB --> A1
    ALB -->|webhooks de resultados| A2
    A1 <--> P
    A1 --> R
    A1 -.lee asignación y mercados.-> C
    A2 <--> C
    A2 <--> P
    A2 <--> K
    A1 <--> K
    A3 <--> K
    A3 -.lee bandejas de salida.-> P
    A3 --> R
    A3 --> S3
```

| Contenedor | Responsabilidad | Escala según |
|---|---|---|
| **App 1: apuestas y billetera** | Recibir apuestas, validar cuota y mercado, manejar apuestas pendientes (ADR-002), mover dinero en la partición del usuario, depósitos, retiros, aplicar los comandos de pago de la liquidación | Apuestas por segundo |
| **App 2: liquidación** | Recibir resultados, descartar duplicados y versiones viejas, orquestar el pago de cada mercado y las correcciones (ADR-004) | Mercados por liquidar |
| **App 3: cuotas y eventos** | Pasar las cuotas del proveedor a Kafka; publicar los eventos de las bandejas de salida; mantener Redis; archivar en S3 | Mensajes por segundo |
| **Aurora, 4 particiones** | Saldos, movimientos, apuestas, marcas de idempotencia, cuentas de la casa y bandeja de salida de cada partición (ADR-001, ADR-006) | Fijo; se agregan particiones |
| **Aurora, catálogo** | Tabla de asignación usuario → partición, mercados, resultados vigentes y su versión | Fijo, poco volumen |
| **Kafka** | Cuotas, resultados, comandos de pago y eventos para otros equipos (ADR-007) | Particiones del tópico |
| **Redis** | Saldo para mostrar, hasta 1 s de atraso (G5) | Lecturas por segundo |
| **S3 con Object Lock** | Archivo inmutable de movimientos durante 5 años | Volumen |

**Dónde corren:** ECS con Fargate, en 3 zonas de una región. El escalado mantiene el uso de la App 1 en 30%: la ráfaga tras un gol (3 veces el pico, 60 s) entra sin esperar contenedores nuevos, que tardan 30–60 s. En local, `docker compose` con PostgreSQL, Kafka y Redis, y una carpeta en lugar de S3.

**Por qué tres aplicaciones:** arrancamos con pocas piezas para que 6 personas puedan operarlas, agrupando módulos que se comportan igual: la App 1 está en el camino de cada apuesta, la App 2 trabaja a ráfagas y la App 3 no toca dinero. Cada responsabilidad sigue siendo un módulo separado (sección 6), así que separar una app más adelante no requiere rediseñar ([ADR-008](decisions/008-tres-aplicaciones-desplegables.md)).

### Fronteras: quién puede hacer qué

- **Solo la App 1 mueve dinero.** Todo cambio de saldo, incluido el pago de una apuesta ganadora, ocurre en una transacción de la partición del usuario. La App 2 no escribe saldos: envía comandos de pago.
- **Cada transacción toca una sola partición.** Nunca se escribe en dos bases a la vez (ADR-001).
- **Los demás equipos solo reciben eventos.** No leen nuestras bases.
- **La tabla de asignación y los mercados** se leen desde una copia en memoria en cada instancia; si el catálogo no responde, se sigue operando con la copia.

## 3. Secuencia: colocación de una apuesta

```mermaid
sequenceDiagram
    autonumber
    actor U as Usuario
    participant A as App 1
    participant M as Memoria de App 1<br/>(asignación, mercados, cuotas)
    participant P as Partición del usuario
    U->>A: apuesta (mercado, selección, cuota vista, monto, código de la app)
    A->>M: ¿partición del usuario? ¿mercado abierto? ¿cuota vigente?
    alt mercado suspendido o cerrado
        A-->>U: rechazada
    else cuota distinta a la vista y sin aceptación automática
        A->>P: transacción: reservar monto, apuesta PENDIENTE_CONFIRMACION a la cuota nueva
        A-->>U: pendiente: "la cuota cambió, ¿aceptás?" (10 s)
    else cuota igual, o aceptación automática
        A->>P: transacción: bloquear saldo, verificar disponible ≥ monto,<br/>movimiento usuario → "apuestas en juego",<br/>apuesta (EN_REVISION si es en vivo), clave de idempotencia, evento en bandeja de salida
        A-->>U: acuse con el saldo nuevo
    end
    Note over A,P: En vivo, tras la espera de revisión: si el mercado no se suspendió,<br/>ACEPTADA. Si no, RECHAZADA y se devuelve el monto (ADR-002).
```

**Pregunta 1, dos apuestas a la vez que superan el saldo:** la transacción bloquea la fila del saldo del usuario. La segunda apuesta espera a que termine la primera, ve el saldo ya descontado y se rechaza por saldo insuficiente. Ambas viven en la misma partición, porque es la del usuario.

**Pregunta 2, timeout y reintento del cliente:** la app genera un código por apuesta y lo reutiliza al reintentar. El servidor arma la clave con el id del usuario autenticado y ese código, para que dos usuarios nunca choquen, y la guarda en la misma transacción que la apuesta. Si el reintento llega después, recibe la respuesta guardada; si llega durante la primera, espera el bloqueo y ve la clave. Nunca se crean dos apuestas.

**Latencia:** el camino no hace llamadas de red a otros servicios; cuotas, mercados y asignación están en memoria. Queda una transacción en Aurora, que confirma cuando el dato está en 4 de 6 copias. El p99 de 400 ms mide este acuse.

## 4. Secuencia: liquidación de un mercado

```mermaid
sequenceDiagram
    autonumber
    participant RS as Proveedor de resultados
    participant L as App 2: entrada de resultados
    participant C as Catálogo
    participant O as App 2: orquestador (varias instancias)
    participant P as Particiones (4)
    participant K as Kafka: comandos de pago
    participant B as App 1: billetera
    RS->>L: resultado (id de mensaje, mercado, timestamp)
    L->>C: ¿id ya visto? ¿versión más nueva que la vigente?
    alt duplicado o versión vieja
        L-->>RS: OK, se descarta
    else versión nueva
        L->>C: transacción: guardar resultado vigente, mercado PAGO_EN_PROCESO,<br/>aviso ResultadoRecibido en bandeja de salida
        L-->>RS: OK
    end
    C->>K: ResultadoRecibido (publicado desde la bandeja de salida)
    K->>O: arranca la liquidación del mercado (menos de 1 s)
    par ganadoras y anuladas
        loop hasta que no queden pendientes
            O->>P: tomar un lote de ganadoras y anuladas<br/>(lock no bloqueante con vencimiento)
            O->>K: un comando por apuesta: pagar o devolver<br/>(clave: apuesta + versión + tipo)
            K->>B: comando
            B->>P: transacción: ¿clave ya aplicada? si no: movimiento<br/>"apuestas en juego" → usuario (ganancia o monto apostado),<br/>apuesta PAGADA o DEVUELTA, clave, evento en bandeja de salida
        end
    and perdedoras
        O->>K: un comando por partición: cerrar perdedoras del mercado
        K->>B: comando
        loop tandas de 5,000 hasta que no queden
            B->>P: una transacción, consultas sobre el conjunto (no apuesta por apuesta):<br/>5,000 abiertas que no ganaron y no están anuladas → PERDIDA,<br/>SUM de sus montos, un movimiento "apuestas en juego" → "resultado de la casa",<br/>5,000 eventos en bandeja de salida
        end
    end
    O->>C: mercado PAGADO
```

**Qué la dispara:** el resultado de cada mercado, no el fin del partido (el mercado "primer gol" se paga en el minuto del gol). La entrada guarda el resultado y, en la misma transacción, un aviso `ResultadoRecibido` que llega al orquestador por Kafka en menos de un segundo. El job de cada minuto es solo la red de seguridad: retoma mercados en `PAGO_EN_PROCESO` que no avanzan.

**Pregunta 3, 500 mil apuestas en un mercado:** ~125 mil por partición. Ganadoras y anuladas mueven dinero de cada usuario: un comando por apuesta, con varias instancias del orquestador tomando lotes en paralelo y los comandos repartidos por usuario en Kafka. Las perdedoras, casi siempre la mayoría, no tocan saldos de usuarios: un comando por partición, en tandas de 5,000 con un movimiento agregado entre cuentas de la casa; repetirlo no cuenta dos veces, porque cada tanda toma solo apuestas abiertas. Ambos grupos corren a la vez. El 95% en 60 s pide ~8,300 apuestas/s, ~2,100 por partición; la cantidad de instancias sale de la prueba de carga.

**Pregunta 4, resultados repetidos, desordenados o corregidos:**
- **Repetido:** el id de mensaje ya visto se descarta en la entrada. Si igual llegara un comando repetido, la clave de idempotencia lo descarta en la billetera.
- **Desordenado:** una versión más vieja que la vigente se descarta.
- **Corrección:** para un mercado ya `PAGADO`, la toma un **flujo de corrección separado**, con logs y alertas propios. Solo procesa las apuestas que cambian de resultado; la billetera mueve la diferencia, salta directo al estado nuevo y lo registra. La regla "qué le corresponde a esta apuesta" vive una sola vez en el dominio y la usan ambos flujos. Automática hasta 24 h hábiles; después, revisión manual. Un saldo negativo se rige por el ADR-003.

## 5. Secuencia de falla: el orquestador se cae a mitad de un mercado

```mermaid
sequenceDiagram
    autonumber
    participant O1 as Orquestador 1
    participant P as Partición
    participant K as Kafka
    participant B as Billetera
    participant J as Job cada 1 minuto
    participant O2 as Orquestador 2
    O1->>P: toma un lote de 500 apuestas (lock vence en 60 s)
    O1->>K: envía 300 comandos
    Note over O1: se cae
    K->>B: los 300 comandos se aplican: 300 apuestas PAGADA
    Note over P: vence el lock: 200 apuestas vuelven a estar disponibles
    J->>O2: hay un mercado en PAGO_EN_PROCESO
    O2->>P: toma las 200 pendientes
    O2->>K: envía 200 comandos
    K->>B: se aplican. Si alguno ya estaba aplicado, la clave lo descarta
    O2->>P: no quedan pendientes: mercado PAGADO
```

**Qué garantiza que nadie cobre dos veces:** la clave de idempotencia se guarda en la misma transacción que el movimiento de dinero. Si un comando se envía dos veces, o Kafka lo entrega dos veces, la segunda vez la billetera encuentra la clave y no hace nada.

**Cuánto se atrasa:** el lock vence en 60 s y el job revisa cada minuto: en el peor caso, la liquidación se retoma unos 2 minutos después de la caída, dentro del límite de 5 minutos para el 100%.

**Por qué 60 s:** el lock debe ser **mucho más largo** que un lote (1–2 s), para que una instancia lenta pero viva no lo pierda, y **lo bastante corto** para recuperar dentro de los 5 minutos. 60 s es ~30 veces un lote y deja ~2 minutos de recuperación en el peor caso.

**Otras fallas** (caída de una partición, de Kafka, de Redis, de un proveedor) están en [operations.md](operations.md).

## 6. Organización del código

Un solo repositorio de Go con tres ejecutables. Cada responsabilidad es un módulo con fronteras propias, aunque varios módulos se desplieguen juntos.

```text
cmd/
  apuestas-billetera/      # App 1: arma y arranca los módulos apuestas y billetera
  liquidacion/             # App 2: resultados y liquidación
  cuotas-eventos/          # App 3: cuotas, publicador de eventos, archivo
internal/
  apuestas/                # colocación, estados de la apuesta, confirmación, revisión en vivo
  billetera/               # movimientos, saldos, idempotencia, depósitos, retiros, comandos de pago
  resultados/              # entrada de resultados, duplicados y versiones
  liquidacion/             # orquestador, lotes, locks con vencimiento, job de recuperación
  correcciones/            # flujo de corrección: apuestas que cambian de resultado y sus comandos
  cuotas/                  # ingreso de cuotas y copia en memoria
  eventos/                 # bandeja de salida → Kafka, Redis, archivo en S3
  particiones/             # tabla de asignación y conexión a la partición de cada usuario
  plataforma/              # piezas compartidas: Kafka, PostgreSQL, logs, métricas
```

Cada módulo se divide en tres capas:

| Capa | Contiene | Puede usar |
|---|---|---|
| `dominio/` | Reglas puras: cálculo del pago, transiciones de estado, validación de montos | Nada externo; se prueba sin base de datos |
| `aplicacion/` | Casos de uso: "colocar apuesta", "aplicar comando de pago" | `dominio` y las interfaces (puertos) que declara |
| `adaptadores/` | HTTP, PostgreSQL, Kafka, Redis | `aplicacion`; implementan los puertos |

**Reglas que se verifican en cada compilación** (con un linter de dependencias):
- Un módulo no importa el interior de otro; solo su interfaz pública.
- `dominio` no importa nada de infraestructura.
- Solo `billetera` escribe en las tablas de saldos y movimientos.

**Por qué esta estructura:** lo más riesgoso son las reglas de dinero; en `dominio`, sin base ni red, se prueban a fondo y rápido. Y como los módulos ya tienen fronteras, separar uno es mover un `cmd/` (ADR-008).

### Patrones usados

| Patrón | Dónde | Para qué |
|---|---|---|
| Puertos y adaptadores (hexagonal) | Todos | Probar reglas sin infraestructura |
| Partida doble | `billetera` | Cada peso sale de una cuenta y entra en otra |
| Saldo de la casa calculado | `billetera` | Ninguna fila compartida se actualiza en cada apuesta |
| Particionado con tabla de asignación | `particiones` | Repartir usuarios y poder mudarlos (ADR-001) |
| Bandeja de salida (*outbox*) | `billetera`, `eventos` | Movimiento y evento se guardan juntos o ninguno |
| Consumidor idempotente | `billetera` | Cada comando se aplica una vez (ADR-004) |
| Máquina de estados | `apuestas`, `liquidacion` | Solo transiciones válidas |
| Cola de trabajo con `SKIP LOCKED` y vencimiento | `liquidacion` | Varias instancias liquidan sin pisarse |
| Procesamiento por tandas | `billetera` | Cerrar perdedoras con una suma por tanda |
| Reintentos con espera creciente | `billetera`, `eventos` | Superar fallas pasajeras (por ejemplo, un relevo de Aurora) |
| Cola de mensajes fallidos (DLQ) | `billetera` | Un pago que siempre falla va a revisión sin frenar a los demás |
| Ampliar y después contraer | Eventos y tablas | Cambiar esquemas sin romper a nadie |
| Modelo de lectura separado | `eventos` → Redis | Mostrar saldo sin cargar las particiones (G5) |

### Patrones considerados y descartados

| Patrón | Por qué no |
|---|---|
| Un microservicio por módulo | Ocho piezas para 6 personas y un salto de red en cada apuesta (ADR-008) |
| *Event sourcing* | Los movimientos ya explican cada saldo; reconstruirlo en cada apuesta es caro |
| CQRS completo | Solo el saldo para mostrar necesita un modelo aparte |
| Motor de flujos (Temporal) | Otra plataforma que operar; los estados en la base alcanzan |
| Transacciones distribuidas | El problema del proxy de dos bases (ADR-001) |
| Captura de cambios (Debezium) para la bandeja | Una pieza más; consultarla cumple los 5 s. Sí se usaría para sincronizar desde la billetera actual, si su base lo permite (G12) |
| Versiones de eventos en paralelo | Duplica los avisos; ampliar y contraer alcanza |
| Un comando por apuesta perdedora | Cientos de miles de mensajes que solo cambian un estado |
