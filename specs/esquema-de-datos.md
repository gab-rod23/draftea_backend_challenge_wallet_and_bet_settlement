# Esquema de datos

Detalle de tablas para quien implemente la billetera. Las decisiones y su porqué están en [data-and-events.md](../docs/data-and-events.md).

**Nombres:** este documento describe el modelo en español; en el código y en la base, todo va en inglés (ver [Nombres en el código](#nombres-en-el-código)).

**Montos:** enteros en centavos (`BIGINT`) junto a su moneda; nunca punto flotante. **Cuotas:** enteros con 4 decimales implícitos (2.15 se guarda como 21500). El pago se redondea hacia abajo al centavo.

## Tablas de cada partición

### `cuentas`
Una cuenta por usuario y moneda, más las cuentas de la casa de la partición (ADR-001).

| Columna | Tipo | Nota |
|---|---|---|
| `id` | UUID | |
| `usuario_id` | UUID, nulo en cuentas de la casa | |
| `tipo` | texto | `USUARIO`, `APUESTAS_EN_JUEGO`, `RESULTADO_CASA`, `DEPOSITOS_EN_TRANSITO`, `RETIROS_EN_PROCESO` |
| `moneda` | texto | `MXN` hoy |
| `saldo` | BIGINT, nulo en cuentas de la casa | Copia de la suma de sus movimientos, actualizada en la misma transacción |
| `version` | BIGINT, nulo en cuentas de la casa | Sube con cada movimiento y ordena los eventos del usuario |

- Única: (`usuario_id`, `moneda`) para cuentas de usuario.
- El saldo de usuario puede ser negativo solo por correcciones y contracargos (ADR-003); apostar y retirar exigen saldo suficiente.
- Las cuentas de la casa no guardan saldo: se calcula sumando sus movimientos y se guarda cada pocos segundos en `totales_casa` (`cuenta_id`, `saldo`, `calculado_en`).

### `movimientos`
Solo se insertan. Ningún usuario de la base tiene permiso para modificarlos o borrarlos.

| Columna | Tipo | Nota |
|---|---|---|
| `id` | UUID | |
| `transaccion_id` | UUID | Agrupa los asientos de una operación; suman cero |
| `cuenta_id` | UUID | |
| `monto` | BIGINT | Positivo entra, negativo sale |
| `tipo` | texto | `DEPOSITO`, `APUESTA`, `PAGO`, `DEVOLUCION`, `CIERRE_PERDEDORAS`, `CORRECCION`, `RETIRO`, `CONTRACARGO` |
| `referencia` | texto | Id de apuesta, de confirmación de pago o de tanda (`mercado:versión:tanda`) |
| `id_proveedor` | texto, nulo | En depósitos: id de confirmación del proveedor, **único para siempre** |
| `retirable_desde` | timestamp, nulo | En pagos de apuestas: ahora + N minutos (ADR-003) |
| `creado_en` | timestamp | |

Ejemplo, Juan apuesta $100: transacción T1 con dos asientos, cuenta de Juan −10000 y `APUESTAS_EN_JUEGO` +10000.

### `apuestas`

| Columna | Tipo | Nota |
|---|---|---|
| `id` | UUID | |
| `usuario_id`, `mercado_id`, `seleccion` | | |
| `cuota` | INTEGER | 4 decimales implícitos |
| `monto`, `moneda` | BIGINT, texto | |
| `estado` | texto | Ver estados abajo |
| `version_resultado` | BIGINT, nulo | Versión que la cerró; sirve para correcciones |
| `pagado` | BIGINT | Lo acreditado hasta ahora; de acá sale la diferencia que mueve una corrección |
| `vence_en` | timestamp, nulo | Fin del plazo de confirmación o de revisión en vivo |
| `lock_hasta` | timestamp, nulo | Lock con vencimiento del orquestador (ADR-004) |

Índice parcial en (`mercado_id`, `seleccion`) solo para apuestas abiertas: la liquidación y el cierre de perdedoras recorren únicamente lo que falta.

**Estados:**

```mermaid
stateDiagram-v2
    [*] --> PENDIENTE_CONFIRMACION: la cuota cambió
    [*] --> EN_REVISION: en vivo
    [*] --> ACEPTADA: prepartido
    PENDIENTE_CONFIRMACION --> EN_REVISION: confirma (en vivo)
    PENDIENTE_CONFIRMACION --> ACEPTADA: confirma (prepartido)
    PENDIENTE_CONFIRMACION --> RECHAZADA: vence o la cuota cambia otra vez
    EN_REVISION --> ACEPTADA: termina la espera sin novedades
    EN_REVISION --> RECHAZADA: el mercado se suspendió
    ACEPTADA --> PAGADA: ganó
    ACEPTADA --> DEVUELTA: anulada
    ACEPTADA --> PERDIDA: perdió
    PAGADA --> PERDIDA: corrección
    PAGADA --> DEVUELTA: corrección
    PERDIDA --> PAGADA: corrección
    PERDIDA --> DEVUELTA: corrección
    DEVUELTA --> PAGADA: corrección
    DEVUELTA --> PERDIDA: corrección
```

Una corrección salta de un estado final a otro, moviendo la diferencia en la misma transacción. Nunca vuelve a un estado abierto: ningún proceso la toma por error.

### `correcciones`
Una fila por apuesta corregida: `apuesta_id`, `version_anterior`, `version_nueva`, `estado_anterior`, `estado_nuevo`, `monto_movido`, `transaccion_id`, `creada_en`. Solo se insertan. Responde a "¿por qué cambió esta apuesta?" sin buscar en los logs.

### `claves_idempotencia`

| Columna | Nota |
|---|---|
| `clave` (PK) | Ver formatos |
| `respuesta` | Lo que se respondió la primera vez, para repetirlo |
| `creada_en` | Se borran a los 15 días |

| Operación | Formato de la clave |
|---|---|
| Colocar apuesta | `apuesta:{usuario_id}:{código de la app}` |
| Confirmar depósito | `deposito:{id de confirmación del proveedor}` |
| Pagar o devolver | `liquidacion:{apuesta_id}:{versión}:{tipo}` |
| Corregir | `correccion:{apuesta_id}:{versión anterior}:{versión nueva}` |
| Cerrar perdedoras | Sin clave: cada tanda toma solo apuestas abiertas |

### `bandeja_salida`
`id` (secuencial), `tipo_evento`, `clave` (usuario o mercado), `contenido` (JSON), `creado_en`, `publicado_en` (nulo hasta publicarse). Se inserta en la misma transacción que el cambio que describe. Dividida por día: las filas publicadas se eliminan a los 3 días borrando el día entero (ya están en Kafka y en S3).

## Tablas del catálogo

| Tabla | Columnas principales |
|---|---|
| `asignacion` | `usuario_id` (PK), `particion`, `pais`, `congelado_hasta` (mudanzas) |
| `mercados` | `id`, `evento_id`, `estado` (`ABIERTO`, `SUSPENDIDO`, `CERRADO`, `PAGO_EN_PROCESO`, `PAGADO`), `resultado_vigente`, `version_vigente`, `resultado_desde` |
| `resultados_recibidos` | `id_mensaje` (PK), `mercado_id`, `version`, `recibido_en`: descarta duplicados; se conserva 30 días |
| `bandeja_salida` | Igual que en las particiones: `ResultadoRecibido`, `MercadoLiquidado` y cambios de mercado salen de acá, con su propio publicador |

## Nombres en el código

El código y la base usan inglés (regla de idioma de [reglas-y-salvaguardas.md](reglas-y-salvaguardas.md#stack)). Los nombres que ya existen en [src/](../src/README.md) son estos; lo que no está acá se traduce literalmente, en `snake_case` para la base y `MAYÚSCULAS` para los valores.

| En los documentos | En el código |
|---|---|
| `cuentas`, `movimientos`, `apuestas`, `correcciones` | `accounts`, `entries`, `bets`, `corrections` |
| `claves_idempotencia` (`clave`, `respuesta`) | `idempotency_keys` (`key`, `response`) |
| `bandeja_salida` (`tipo_evento`, `clave`, `contenido`) | `outbox` (`type`, `kafka_key`, `payload`) |
| `asignacion`, `mercados`, `resultados_recibidos`, `totales_casa` | `assignments`, `markets`, `received_results`, `house_totals` |
| `usuario_id`, `transaccion_id`, `cuenta_id`, `monto`, `saldo`, `moneda`, `referencia`, `creado_en` | `user_id`, `transaction_id`, `account_id`, `amount`, `balance`, `currency`, `reference`, `created_at` |
| Cuentas: `USUARIO`, `APUESTAS_EN_JUEGO`, `RESULTADO_CASA`, `DEPOSITOS_EN_TRANSITO`, `RETIROS_EN_PROCESO` | `USER`, `BETS_IN_PLAY`, `HOUSE_RESULT`, `DEPOSITS_IN_TRANSIT`, `WITHDRAWALS_IN_PROGRESS` |
| Apuestas: `PENDIENTE_CONFIRMACION`, `EN_REVISION`, `ACEPTADA`, `RECHAZADA`, `PAGADA`, `PERDIDA`, `DEVUELTA` | `PENDING_CONFIRMATION`, `IN_REVIEW`, `ACCEPTED`, `REJECTED`, `PAID`, `LOST`, `REFUNDED` |
| Mercados: `ABIERTO`, `SUSPENDIDO`, `CERRADO`, `PAGO_EN_PROCESO`, `PAGADO` | `OPEN`, `SUSPENDED`, `CLOSED`, `SETTLING`, `SETTLED` |
| Operaciones y rechazos: `DEPOSITO`, `APUESTA`, `SALDO_INSUFICIENTE` | `DEPOSIT`, `BET`, `INSUFFICIENT_BALANCE` |
| Eventos: `SaldoCambiado`, `ResultadoRecibido`, `MercadoLiquidado` | `BalanceChanged`, `ResultReceived`, `MarketSettled` |
| Tópicos de Kafka: `billetera`, `apuestas`, `mercados` | `wallet`, `bets`, `markets` |
| Claves de idempotencia: `apuesta:…`, `deposito:…`, `liquidacion:…`, `correccion:…` | `bet:…`, `deposit:…`, `settlement:…`, `correction:…` |
| Carpetas y casos de uso: `dominio/`, `aplicacion/`, `adaptadores/`, `Aplicar` | `domain/`, `application/`, `adapters/`, `Apply` |

## Criterios de aceptación

- Un test concurrente con N apuestas simultáneas del mismo usuario nunca deja el saldo por debajo de cero.
- Repetir cualquier comando con la misma clave no cambia saldos ni crea filas nuevas.
- La verificación diaria de [data-and-events.md](../docs/data-and-events.md) (sección 1) no encuentra diferencias después de una prueba de carga con liquidaciones y correcciones.
