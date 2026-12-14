# Arquitectura

Este documento describe las piezas del sistema, cómo se comunican y cómo se organiza el código. Las razones de cada elección están en los [ADRs](decisions/README.md); los datos y eventos, en [data-and-events.md](data-and-events.md).

## 1. Contexto

Qué hace el sistema y con quién habla.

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
| **App 2: liquidación** | Recibir resultados, descartar duplicados y versiones viejas, orquestar el pago de cada mercado (ADR-004) | Mercados por liquidar |
| **App 3: cuotas y eventos** | Pasar las cuotas del proveedor a Kafka; publicar los eventos de las bandejas de salida; mantener Redis; archivar en S3 | Mensajes por segundo |
| **Aurora, 4 particiones** | Saldos, movimientos, apuestas, marcas de idempotencia, cuentas de la casa y bandeja de salida de cada partición (ADR-001, ADR-006) | Fijo; se agregan particiones |
| **Aurora, catálogo** | Tabla de asignación usuario → partición, mercados, resultados vigentes y su versión | Fijo, poco volumen |
| **Kafka** | Cuotas, resultados, comandos de pago y eventos para otros equipos (ADR-007) | Particiones del tópico |
| **Redis** | Saldo para mostrar, hasta 1 s de atraso (G5) | Lecturas por segundo |
| **S3 con Object Lock** | Archivo inmutable de movimientos durante 5 años | Volumen |

**Dónde corren:** las tres aplicaciones en contenedores sobre Amazon ECS con Fargate, en 3 zonas de una región. El escalado automático mantiene el uso de la App 1 en 30%, con un mínimo de contenedores: la ráfaga tras un gol (3 veces el pico sostenido, 60 s) entra en el margen sin esperar contenedores nuevos, que tardan entre 30 y 60 s en arrancar. En local, todo corre con `docker compose`: PostgreSQL, Kafka y Redis en contenedores, y S3 reemplazado por una carpeta.

**Por qué tres aplicaciones:** agrupan módulos que se comportan igual. La App 1 está en el camino de cada apuesta y no puede depender de un salto de red interno; la App 2 trabaja a ráfagas cuando terminan los partidos y no debe quitarle recursos a las apuestas; la App 3 solo mueve mensajes y no toca dinero. Dentro de cada app, cada responsabilidad es un módulo separado (sección 6).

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

**Pregunta 2, timeout y reintento del cliente:** la app genera un código único por apuesta y reutiliza el mismo código al reintentar. El servidor arma la clave de idempotencia combinando el id del usuario autenticado con ese código, así dos usuarios nunca chocan y nadie puede afectar las operaciones de otro con un código ajeno. La clave se guarda en la misma transacción que la apuesta. Si el reintento llega después de que la primera se guardó, se responde con el resultado ya guardado; si llega mientras la primera está en curso, espera el bloqueo y luego ve la clave. Nunca se crean dos apuestas.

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

**Pregunta 3, 500 mil apuestas en un mercado:** cada partición tiene unas 125 mil. Las ganadoras y anuladas mueven dinero de cada usuario, así que van con un comando por apuesta: varias instancias del orquestador toman lotes en paralelo, saltando los bloqueados, y los comandos se reparten en Kafka por usuario, así que varias instancias de la billetera los aplican en paralelo. Las perdedoras, que suelen ser la mayoría, no cambian ningún saldo de usuario: se cierran con un comando por partición, en tandas de 5,000, cada tanda con un solo movimiento agregado entre cuentas de la casa. Repetir el comando no cuenta dos veces, porque cada tanda solo toma apuestas todavía abiertas. Los dos grupos se procesan al mismo tiempo. Hacen falta unas 8,300 apuestas por segundo para pagar el 95% en 60 s, unas 2,100 por partición. La cifra exacta de instancias sale de la prueba de carga ([operations.md](operations.md)).

**Pregunta 4, resultados repetidos, desordenados o corregidos:**
- **Repetido:** el id de mensaje ya visto se descarta en la entrada. Si igual llegara un comando repetido, la clave de idempotencia lo descarta en la billetera.
- **Desordenado:** una versión más vieja que la vigente se descarta.
- **Corrección:** una versión nueva para un mercado ya `PAGADO` no reactiva la liquidación normal: la toma un **flujo de corrección separado**, con logs, métricas y alertas propios. Calcula qué apuestas cambian de resultado (las que pierden en ambas versiones no se tocan) y envía un comando de corrección por cada una. La billetera, en una transacción, mueve la diferencia, cambia el estado directamente al nuevo y registra la corrección en su tabla. La regla "qué le corresponde a esta apuesta con este resultado" vive una sola vez en el dominio y la usan ambos flujos. Se aplica sola hasta 24 h hábiles; después, revisión manual. Si el saldo queda negativo, aplica el ADR-003.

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

**Por qué 60 s:** el lock tiene que cumplir dos condiciones. Debe ser **mucho más largo** que lo que tarda una instancia en procesar un lote (tomar 500 apuestas y enviar sus comandos lleva 1 o 2 segundos), para que una instancia lenta pero viva no pierda su lote y otra lo repita. Y debe ser **lo bastante corto** para que, sumado al job de cada minuto y al reproceso, la recuperación entre en los 5 minutos con margen. 60 s cumple ambas: unas 30 veces el tiempo de un lote, y unos 2 minutos de recuperación en el peor caso.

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

**Por qué esta estructura:** lo más riesgoso del sistema son las reglas de dinero (pagos, reversas, saldo disponible). Tenerlas en `dominio`, sin base de datos ni red, permite probarlas a fondo con pruebas rápidas. Y como los módulos ya tienen fronteras, separar uno en su propia aplicación el día de mañana es mover un `cmd/`, no reescribir.

### Patrones usados

| Patrón | Dónde | Para qué |
|---|---|---|
| Puertos y adaptadores (hexagonal) | Todos los módulos | Probar reglas sin infraestructura; cambiar PostgreSQL o Kafka sin tocar el dominio |
| Contabilidad de partida doble | `billetera` | Cada peso sale de una cuenta y entra en otra; la suma siempre cierra |
| Particionado con tabla de asignación | `particiones` | Repartir usuarios y poder mudarlos (ADR-001) |
| Bandeja de salida (*outbox*) | `billetera`, `eventos` | Que un movimiento de dinero y su evento se guarden juntos o ninguno |
| Consumidor idempotente | `billetera` | Aplicar cada comando una sola vez aunque llegue repetido (ADR-004) |
| Máquina de estados | `apuestas`, `liquidacion` | Transiciones válidas de apuestas y mercados; confirmación y vencimiento no compiten |
| Cola de trabajo con `SKIP LOCKED` y vencimiento | `liquidacion` | Varias instancias liquidan el mismo mercado sin pisarse |
| Modelo de lectura separado | `eventos` → Redis | Mostrar el saldo sin cargar las particiones (G5) |

### Patrones considerados y descartados

| Patrón | Por qué no |
|---|---|
| Un microservicio por módulo | Más piezas que operar para 6 personas y un salto de red en cada apuesta. La separación queda en el código. |
| *Event sourcing* (el saldo se reconstruye solo desde los eventos) | Los movimientos ya son inmutables y explican cada saldo; guardar además el saldo calculado evita reconstruir en cada apuesta. |
| CQRS completo | Solo el saldo para mostrar necesita un modelo de lectura aparte; el resto se lee de la partición. |
| Motor de flujos (por ejemplo, Temporal) para la liquidación | Resuelve reintentos y estados, pero es otra plataforma que operar; los estados en la base y la idempotencia alcanzan. |
| Transacciones distribuidas entre bases | Es el problema del proxy que descartamos en el ADR-001. |
