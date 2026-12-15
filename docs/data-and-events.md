# Datos y eventos

Qué se guarda, dónde y qué reciben los otros equipos. Primero las respuestas a las preguntas 5 y 6; después, el modelo que las sostiene. Detalle de tablas en [specs/esquema-de-datos.md](../specs/esquema-de-datos.md) y formato de eventos en [specs/contrato-de-eventos.md](../specs/contrato-de-eventos.md). Razones de cada tecnología: ADRs [006](decisions/006-base-de-datos-aurora-postgresql.md) y [007](decisions/007-mensajeria-kafka.md).

## 1. Fuente de verdad del saldo (pregunta 5)

**La fuente de verdad son los movimientos**, un registro contable de partida doble que solo se inserta. Cada operación es una transacción cuyos asientos **suman cero**. Ejemplo, Juan apuesta $100: cuenta de Juan −10000 centavos, cuenta de la casa "apuestas en juego" +10000.

- **Cuentas de usuario:** la columna `saldo` es una copia de la suma de sus movimientos, actualizada en la misma transacción para no sumar en cada apuesta.
- **Cuentas de la casa:** no tienen copia. Si cada apuesta actualizara una fila de la casa, las ~3,000 apuestas/s de una partición harían fila para bloquearla (a 2 ms cada una, no pasan de 500/s). Su saldo se calcula con una suma cada pocos segundos, para reportes: nadie aprueba nada con él.

**Cómo se demuestra** (job diario, alerta ante cualquier diferencia):
1. Cada transacción suma cero.
2. Para cada cuenta de usuario, la suma de sus movimientos es igual a su `saldo`.
3. La suma de los movimientos de "apuestas en juego" es igual a la suma de los montos de las apuestas abiertas de la partición.
4. Los depósitos y retiros coinciden con los reportes del proveedor de pagos.
5. Cada evento en S3 tiene su movimiento y viceversa.

**Cómo se reconstruye:** se recalcula `saldo` sumando los movimientos de la cuenta. Si una partición se perdiera por completo, los movimientos archivados en S3 permiten rearmarla.

**Para el regulador:** cada cambio de saldo es un asiento con tipo, referencia y fecha, en orden por `version` de la cuenta, archivado sin posibilidad de modificarse durante 5 años.

## 2. Eventos para otros equipos (pregunta 6)

| Tópico | Clave (define el orden) | Eventos |
|---|---|---|
| `billetera` | `usuario_id` | `DepositoAcreditado`, `RetiroSolicitado`, `RetiroCompletado`, `RetiroFallido`, `SaldoAjustado` |
| `apuestas` | `usuario_id` | `ApuestaAceptada`, `ApuestaRechazada`, `ApuestaLiquidada`, `ApuestaReliquidada` |
| `mercados` | `mercado_id` | `MercadoLiquidado` (cantidad de apuestas y montos por resultado) |

**Quién usa qué:** notificaciones y bonos, `apuestas` y `billetera`; riesgo, `apuestas`; analítica y regulatorio, los tres. Los tópicos internos (cuotas, resultados, comandos) no son un contrato y pueden cambiar sin aviso.

**Esquema:** JSON Schema en AWS Glue Schema Registry, con un sobre común ([contrato completo](../specs/contrato-de-eventos.md)):

```json
{ "id_evento": "8b1c…", "tipo": "ApuestaLiquidada", "version_esquema": 1,
  "ocurrido_en": "2026-12-13T21:04:05Z", "clave": "usuario-123", "secuencia": 4182,
  "contenido": { "apuesta_id": "a-77…", "resultado": "GANADA",
                 "monto": 10000, "pagado": 20000, "moneda": "MXN" } }
```

`id_evento` sirve para descartar duplicados; `secuencia` crece de a uno por usuario y permite detectar huecos y desorden; montos en centavos con su moneda.

**Un evento por apuesta, también las perdedoras:** el cierre en tandas inserta sus eventos en la misma transacción. Un único aviso por partido obligaría a cada equipo a copiar las apuestas y repetir la regla de liquidación, no daría a regulatorio el registro por apuesta y rompería el orden por usuario. El resumen va en `MercadoLiquidado`.

### Garantías

| Garantía | Qué pueden asumir los consumidores |
|---|---|
| **Al menos una vez** | Ningún evento se pierde; puede llegar repetido: descartar por `id_evento` |
| **Orden por clave** | Los eventos de un usuario (o mercado) llegan en orden. Entre usuarios no hay orden |
| **Solo hechos confirmados** | Se publica después de confirmada la transacción |
| **Demora** | p99 < 5 s hasta la confirmación de Kafka. Normal: 100–200 ms; pico de perdedoras: 2–3 s; ante fallas se atrasa sin perder nada |
| **Relectura** | 7 días en Kafka; la historia completa, 5 años en S3 |

**Cómo se cumplen:** el evento se guarda en una **bandeja de salida**, en la misma transacción que el cambio. Un publicador por partición la lee ~10 veces por segundo en orden, envía a Kafka y recién después marca lo enviado: una caída reenvía algunos (duplicados), pero nunca pierde uno. Hay un solo publicador activo por partición, para no desordenar los eventos de un usuario; por eso no se promete 1 s, que el pico de perdedoras rompería. Una alarma salta si el evento más viejo sin publicar supera los 5 s. *Descartado:* leer el registro de cambios de PostgreSQL (Debezium): una pieza más, y los 5 s se cumplen sin ella.

### Evolución de esquemas

Un solo tópico por tipo, sin versiones en paralelo. Todo cambio sigue **ampliar y después contraer**:

1. **Ampliar:** se agregan campos junto a los existentes; los consumidores ignoran los que no conocen. Ejemplo: para separar `monto` en `monto_propio` y `monto_bono`, durante la transición viajan los tres.
2. **Nunca** se cambia el significado ni el tipo de un campo. Si cambia el significado (de centavos a pesos), se agrega un campo con otro nombre.
3. **Avisar:** sacar un campo se anuncia con **3 meses** de plazo.
4. **Contraer:** vencido el plazo, se saca el campo viejo.
5. El registro de esquemas lo hace cumplir en cada despliegue.

*Descartado:* `apuestas.v2` en paralelo con la anterior: duplica cada aviso y las copias podrían diferir.

## 3. Almacenes

| Almacén | Qué guarda | Por qué ahí |
|---|---|---|
| **Aurora PostgreSQL, 4 particiones** | Cuentas, movimientos, apuestas, correcciones, claves de idempotencia, bandeja de salida | Lo que cambia junto en una transacción vive en la partición del usuario |
| **Aurora PostgreSQL, catálogo** | Asignación usuario → partición, mercados, resultado vigente | Datos que no son de un usuario |
| **Redis** | Saldo para mostrar | 240 mil lecturas/s sin tocar las particiones |
| **Kafka** | Cuotas, resultados, comandos de liquidación, eventos públicos | Orden por clave, relectura, varios lectores |
| **S3 con Object Lock** | Archivo de movimientos y eventos, 5 años | Barato e inmutable durante el plazo |

**Montos** en centavos enteros con su moneda; **cuotas** con 4 decimales implícitos (2.15 → 21500); el pago se redondea hacia abajo.

**Esquema de cada partición** (columnas completas en [specs](../specs/esquema-de-datos.md)):

| Tabla | Clave y columnas principales |
|---|---|
| `cuentas` | `id`; única (`usuario_id`, `moneda`); `tipo`, `saldo` y `version` (nulos en la casa) |
| `movimientos` | `id`; `transaccion_id`, `cuenta_id`, `monto` ± en centavos, `tipo`, `referencia`; solo inserción |
| `apuestas` | `id`; `usuario_id`, `mercado_id`, `seleccion`, `cuota`, `monto`, `estado`, `version_resultado`, `lock_hasta` |
| `correcciones` | `apuesta_id`, versiones y estados anterior y nuevo, `monto_movido` |
| `claves_idempotencia` | `clave` (PK), `respuesta` guardada |
| `bandeja_salida` | `id` secuencial, `clave`, `contenido`, `publicado_en` |

**Claves de idempotencia:** `apuesta:{usuario}:{código de la app}`, `deposito:{id del proveedor}`, `liquidacion:{apuesta}:{versión}:{tipo}` y `correccion:{apuesta}:{versión anterior}:{versión nueva}`. Se guardan en la misma transacción que el cambio y se conservan **15 días**, que cubren reintentos (minutos) y correcciones (24 h hábiles, ~4 días corridos). En depósitos, además, el id de confirmación del proveedor es único para siempre: una confirmación repetida meses después tampoco acredita dos veces.

**Estados de la apuesta:** pendiente de confirmación, en revisión, aceptada, rechazada, pagada, perdida y devuelta. Una corrección salta de un estado final a otro y queda registrada en la tabla de correcciones; nunca vuelve a un estado abierto.

## 4. Patrones de acceso

| Operación | Frecuencia en el pico | Cómo se resuelve |
|---|---|---|
| Colocar apuesta | 12 mil/s (ráfaga) | Una transacción: bloquear la cuenta, insertar apuesta, dos asientos, clave y evento |
| Mostrar saldo | 240 mil/s | Redis; si falta, la réplica de lectura |
| Confirmar depósito | Bajo | Clave `deposito:…`; un duplicado recibe la respuesta guardada |
| Pedir retiro | Bajo | Verifica saldo retirable y lo reserva en "retiros en proceso" |
| Pagar o devolver | Hasta ~8 mil/s | Una transacción con clave `liquidacion:…` |
| Cerrar perdedoras | Tandas de 5,000 | `UPDATE … RETURNING monto`, un `SUM` para un asiento agregado e `INSERT … SELECT` de los eventos |
| Retomar liquidación | Cada 1 min | Mercados `PAGO_EN_PROCESO`; apuestas con lock vencido |
| Historial de un usuario | Medio | Movimientos por cuenta y fecha, en la réplica |
| Auditoría | Diario | Consultas sobre S3 (Athena) |

## 5. Modelo de consistencia

| Dato | Consistencia | En la práctica |
|---|---|---|
| Saldo al debitar | **Fuerte**, en la partición | La cuenta se bloquea: dos apuestas simultáneas no superan el saldo |
| Saldo para mostrar | Eventual, hasta 1 s | La respuesta de la apuesta ya trae el saldo nuevo; otras pantallas pueden tardar 1 s |
| Asignación, mercados y cuotas en memoria | Eventual, segundos | La espera de revisión en vivo cubre un mercado recién suspendido (ADR-002) |
| Entre particiones | Sin transacciones | Cada operación toca una sola partición |
| Eventos | Eventual, segundos | Se publican después de confirmada la transacción |
