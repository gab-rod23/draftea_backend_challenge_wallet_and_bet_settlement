# Datos y eventos

Qué se guarda, dónde, cómo se lee y qué reciben los otros equipos. Las piezas están descritas en [architecture.md](architecture.md); las razones de cada tecnología, en los ADRs [006](decisions/006-base-de-datos-aurora-postgresql.md) y [007](decisions/007-mensajeria-kafka.md).

## 1. Almacenes

| Almacén | Qué guarda | Por qué ahí |
|---|---|---|
| **Aurora PostgreSQL, 4 particiones** | Cuentas, movimientos, apuestas, claves de idempotencia, bandeja de salida | Todo lo que cambia junto en una transacción vive en la partición del usuario |
| **Aurora PostgreSQL, catálogo** | Asignación usuario → partición, mercados, resultado vigente | Datos que no pertenecen a un usuario |
| **Redis** | Saldo para mostrar | 240 mil lecturas/s en el pico sin tocar las particiones |
| **Kafka** | Cuotas, resultados, comandos de liquidación, eventos públicos | Orden por clave, relectura, varios lectores |
| **S3 con Object Lock** | Archivo de movimientos y eventos durante 5 años | Barato e inmutable: no se puede modificar ni borrar durante el plazo |

**Montos:** siempre enteros en centavos (`BIGINT`) junto a su moneda. Nunca decimales de punto flotante. **Cuotas:** enteros con 4 decimales implícitos (2.15 se guarda como 21500). El pago se redondea hacia abajo al centavo.

## 2. Esquema de cada partición

### Cuentas
Cada usuario tiene una cuenta por moneda. Además, cada partición tiene sus cuentas de la casa (ADR-001).

| Columna | Tipo | Nota |
|---|---|---|
| `id` | UUID | |
| `usuario_id` | UUID, nulo en cuentas de la casa | |
| `tipo` | texto | `USUARIO`, `APUESTAS_EN_JUEGO`, `RESULTADO_CASA`, `DEPOSITOS_EN_TRANSITO`, `RETIROS_EN_PROCESO` |
| `moneda` | texto | `MXN` hoy |
| `saldo` | BIGINT, nulo en cuentas de la casa | Solo cuentas de usuario: copia de la suma de sus movimientos, actualizada en la misma transacción |
| `version` | BIGINT, nulo en cuentas de la casa | Solo cuentas de usuario: sube con cada movimiento y ordena sus eventos |

**Las cuentas de la casa no guardan saldo.** Si cada apuesta actualizara la fila de `APUESTAS_EN_JUEGO`, las ~3,000 apuestas/s de una partición harían fila para bloquearla (a 2 ms cada una, no pasan más de 500/s). Sus movimientos solo se insertan, y su saldo se **calcula con una suma** cada pocos segundos, para reportes y conciliación: nadie aprueba nada con él.

Única: (`usuario_id`, `moneda`) para cuentas de usuario. El saldo de usuario puede ser negativo solo por correcciones y contracargos (ADR-003); las reglas de apuesta y retiro exigen saldo suficiente.

### Movimientos (registro contable)
Solo se insertan. Ningún usuario de la base tiene permiso para modificarlos o borrarlos.

| Columna | Tipo | Nota |
|---|---|---|
| `id` | UUID | |
| `transaccion_id` | UUID | Agrupa los asientos de una operación; **suman cero** |
| `cuenta_id` | UUID | |
| `monto` | BIGINT | Positivo entra, negativo sale |
| `tipo` | texto | `DEPOSITO`, `APUESTA`, `PAGO`, `DEVOLUCION`, `CIERRE_PERDEDORAS`, `REVERSA`, `RETIRO`, `CONTRACARGO` |
| `referencia` | texto | Id de apuesta, de confirmación de pago o de tanda (`mercado:versión:tanda`) |
| `retirable_desde` | timestamp, nulo | En pagos de apuestas: ahora + N minutos (ADR-003) |
| `creado_en` | timestamp | |

**Ejemplo, Juan apuesta $100:** transacción T1 con dos asientos: cuenta de Juan −10000, `APUESTAS_EN_JUEGO` +10000.

### Apuestas

| Columna | Tipo | Nota |
|---|---|---|
| `id` | UUID | |
| `usuario_id`, `mercado_id`, `seleccion` | | |
| `cuota` | INTEGER | 4 decimales implícitos |
| `monto`, `moneda` | BIGINT, texto | |
| `estado` | texto | Ver máquina de estados abajo |
| `version_resultado` | BIGINT, nulo | Versión que la cerró; sirve para correcciones |
| `pagado` | BIGINT | Lo acreditado hasta ahora; facilita reversas y auditoría |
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

### Correcciones
Una fila por apuesta corregida: `apuesta_id`, `version_anterior`, `version_nueva`, `estado_anterior`, `estado_nuevo`, `monto_movido`, `transaccion_id`, `creada_en`. Solo se insertan. Responde a "¿por qué cambió esta apuesta?" sin buscar en los logs.

### Claves de idempotencia

| Columna | Nota |
|---|---|
| `clave` (PK) | Ver tabla de formatos |
| `respuesta` | Lo que se respondió la primera vez, para repetirlo |
| `creada_en` | Se conservan 15 días, salvo las de depósitos (ver abajo) |

| Operación | Formato de la clave |
|---|---|
| Colocar apuesta | `apuesta:{usuario_id}:{código de la app}` |
| Confirmar depósito | `deposito:{id de confirmación del proveedor}` |
| Pagar o devolver | `liquidacion:{apuesta_id}:{versión}:{tipo}` |
| Corregir | `correccion:{apuesta_id}:{versión anterior}:{versión nueva}` |
| Cerrar perdedoras | No necesita clave: cada tanda toma solo apuestas abiertas |

**15 días** cubren los reintentos (minutos) y las correcciones (24 h hábiles, ~4 días corridos). **Depósitos:** el id de confirmación del proveedor es único para siempre en los movimientos: una confirmación repetida meses después tampoco acredita dos veces.

### Bandeja de salida
`id` (secuencial), `tipo_evento`, `clave` (usuario o mercado), `contenido` (JSON), `creado_en`, `publicado_en` (nulo hasta publicarse). Se inserta en la misma transacción que el cambio que describe. Dividida por día: las filas publicadas se eliminan a los 3 días borrando el día entero (ya están en Kafka y en S3).

**Publicador (App 3):** un bucle por partición que, ~10 veces por segundo, lee hasta 1,000 filas sin publicar en orden de `id`, las envía a Kafka, espera su confirmación y las marca con `publicado_en`. Primero se envía y después se marca: una caída reenvía algunas (duplicados que se descartan por `id_evento`), pero nunca pierde una. Capacidad: ~10,000 eventos/s por partición. **Un solo publicador activo por partición** (lock de 10 s, uno en espera), para no desordenar los eventos de un usuario. *Descartado:* leer el registro de cambios de PostgreSQL (Debezium): casi sin demora, pero una pieza más que operar, y los 5 s se cumplen sin ella.

## 3. Esquema del catálogo

| Tabla | Columnas principales |
|---|---|
| `asignacion` | `usuario_id` (PK), `particion`, `pais` |
| `mercados` | `id`, `evento_id`, `estado` (`ABIERTO`, `SUSPENDIDO`, `CERRADO`, `PAGO_EN_PROCESO`, `PAGADO`), `resultado_vigente`, `version_vigente`, `resultado_desde` |
| `resultados_recibidos` | `id_mensaje` (PK), `mercado_id`, `version`, `recibido_en`: descarta duplicados; se conserva 30 días |

## 4. Patrones de acceso

| Operación | Frecuencia en el pico | Cómo se resuelve |
|---|---|---|
| Colocar apuesta | 12 mil/s (ráfaga) | Una transacción en la partición: bloquear la cuenta del usuario, insertar apuesta, dos asientos, clave y evento |
| Mostrar saldo | 240 mil/s | Redis; si falta el dato, la réplica de lectura de la partición |
| Confirmar depósito | Bajo | Transacción con clave `deposito:…`; un duplicado devuelve la respuesta guardada |
| Pedir retiro | Bajo | Verifica saldo retirable (saldo menos pagos con `retirable_desde` futuro) y mueve el monto a `RETIROS_EN_PROCESO` |
| Pagar o devolver una apuesta | Hasta unas 8 mil/s al liquidar | Transacción en la partición con clave `liquidacion:…` |
| Cerrar perdedoras | Tandas de 5,000 | Una transacción por tanda, con consultas sobre el conjunto: `UPDATE` de 5,000 apuestas abiertas con `RETURNING monto`, `SUM` para un asiento agregado e `INSERT … SELECT` de sus eventos |
| Retomar liquidación | Cada 1 min | Mercados `PAGO_EN_PROCESO` en el catálogo; apuestas con `lock_hasta` vencido |
| Historial de un usuario | Medio | Movimientos por `cuenta_id` y fecha, en la réplica de lectura |
| Auditoría y conciliación | Diario | Consultas sobre el archivo en S3 (por ejemplo, con Athena) |

## 5. Modelo de consistencia

| Dato | Consistencia | Qué significa en la práctica |
|---|---|---|
| Saldo al debitar | **Fuerte**, dentro de la partición | La cuenta se bloquea durante la transacción: dos apuestas simultáneas no pueden superar el saldo |
| Saldo para mostrar | Eventual, hasta 1 s | Tras apostar, la respuesta ya trae el saldo nuevo; otras pantallas pueden ver el anterior durante un segundo |
| Asignación, mercados y cuotas en memoria | Eventual, segundos | Una instancia puede tardar un instante en ver un mercado suspendido. La espera de revisión en vivo cubre ese caso (ADR-002) |
| Entre particiones | No hay transacciones | Cada operación toca una sola partición; los totales de la casa se suman aparte |
| Eventos para otros equipos | Eventual, segundos | Se publican desde la bandeja de salida después de confirmada la transacción |

## 6. Fuente de verdad del saldo (pregunta 5)

**La fuente de verdad son los movimientos.** En las cuentas de usuario, la columna `saldo` es una copia que se actualiza en la misma transacción para no sumar en cada apuesta. Las cuentas de la casa no tienen copia: su saldo es siempre la suma.

**Cómo se demuestra** (job diario, alerta ante cualquier diferencia):
1. Cada transacción suma cero.
2. Para cada cuenta de usuario, la suma de sus movimientos es igual a su `saldo`.
3. La suma de los movimientos de `APUESTAS_EN_JUEGO` es igual a la suma de los montos de las apuestas abiertas de la partición.
4. Los depósitos y retiros coinciden con los reportes del proveedor de pagos.
5. Cada evento en S3 tiene su movimiento y viceversa.

**Cómo se reconstruye:** se recalcula `saldo` sumando los movimientos de la cuenta. Si una partición se perdiera por completo, los movimientos archivados en S3 permiten rearmarla.

**Para el regulador:** cada cambio de saldo es un asiento con tipo, referencia y fecha, en orden por `version` de la cuenta, archivado sin posibilidad de modificarse durante 5 años.

## 7. Eventos para otros equipos (pregunta 6)

### Tópicos públicos

| Tópico | Clave (define el orden) | Eventos |
|---|---|---|
| `billetera` | `usuario_id` | `DepositoAcreditado`, `RetiroSolicitado`, `RetiroCompletado`, `RetiroFallido`, `SaldoAjustado` (corrección o contracargo) |
| `apuestas` | `usuario_id` | `ApuestaAceptada`, `ApuestaRechazada`, `ApuestaLiquidada`, `ApuestaReliquidada` |
| `mercados` | `mercado_id` | `MercadoLiquidado` (resumen: cantidad de apuestas y montos por resultado) |

Los tópicos internos (cuotas, resultados, comandos de liquidación) no son un contrato con otros equipos y pueden cambiar sin aviso.

**Quién usa qué:** notificaciones y bonos, `apuestas` y `billetera`; riesgo, `apuestas`; analítica y regulatorio, los tres. Bonos recibe depósitos y apuestas para sus promociones (ADR-005).

### Formato

Cada evento viaja con un sobre común y su contenido:

```json
{
  "id_evento": "8b1c…",
  "tipo": "ApuestaLiquidada",
  "version_esquema": 1,
  "ocurrido_en": "2026-12-13T21:04:05.120Z",
  "clave": "usuario-123",
  "secuencia": 4182,
  "contenido": {
    "apuesta_id": "a-77…",
    "mercado_id": "m-9…",
    "resultado": "GANADA",
    "monto": 10000,
    "pagado": 20000,
    "moneda": "MXN",
    "version_resultado": 1765659845
  }
}
```

- `id_evento`: único; sirve para descartar duplicados.
- `secuencia`: crece de a uno por usuario (es la `version` de su cuenta, o el contador de sus apuestas); permite detectar huecos y desorden.
- Montos en centavos, siempre con moneda.
- Cada perdedora genera su `ApuestaLiquidada`, insertado en la misma tanda. Un único aviso por partido obligaría a cada equipo a copiar las apuestas y repetir la regla de liquidación (anuladas, correcciones), no daría a regulatorio el registro por apuesta y rompería el orden por usuario. El resumen va en `MercadoLiquidado`.

Los esquemas se publican como JSON Schema en un registro de esquemas (AWS Glue Schema Registry), que controla cada cambio en el despliegue (ver "Evolución de esquemas").

### Garantías

| Garantía | Qué pueden asumir los consumidores |
|---|---|
| **Entrega al menos una vez** | Ningún evento se pierde. Puede llegar repetido: deben descartar por `id_evento` |
| **Orden por clave** | Los eventos de un mismo usuario (o mercado) llegan en el orden en que ocurrieron. Entre usuarios distintos no hay orden |
| **Solo hechos confirmados** | Un evento se publica después de confirmada la transacción que describe; nunca se publica algo que no ocurrió |
| **Demora** | p99 < 5 s hasta la confirmación de Kafka. Normal: 100–200 ms; pico de perdedoras: 2–3 s; ante fallas (relevo de Aurora) se atrasa sin perder nada |
| **Relectura** | Los tópicos conservan 7 días; la historia completa está en S3 durante 5 años |

**Cómo se cumplen:** la bandeja de salida se guarda con el cambio y el publicador la envía en orden (sección 2). Una alarma salta si la fila más vieja sin publicar supera los 5 s. No se promete 1 s: el pico de perdedoras lo rompería, salvo con más publicadores, que desordenarían los eventos.

### Evolución de esquemas

Un solo tópico por tipo, sin versiones en paralelo. Todo cambio sigue **ampliar y después contraer**:

1. **Ampliar:** se agregan campos (o tipos de evento) junto a los existentes, en el mismo tópico. Los consumidores deben ignorar campos que no conocen. Ejemplo: para separar `monto` en `monto_propio` y `monto_bono`, durante la transición viajan los tres.
2. **Nunca** se cambia el significado ni el tipo de un campo existente. Si cambia el significado (por ejemplo, de centavos a pesos), se agrega un campo con otro nombre.
3. **Avisar:** sacar un campo se anuncia a los equipos con **3 meses** de plazo para migrar.
4. **Contraer:** vencido el plazo, se saca el campo viejo.
5. El registro de esquemas verifica cada cambio en el despliegue: rechaza modificar un campo existente y solo permite sacar uno anunciado como obsoleto.

*Descartado:* `apuestas.v2` en paralelo con la anterior: duplica cada aviso y las copias podrían diferir.
