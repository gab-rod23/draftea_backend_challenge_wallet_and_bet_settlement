# Épica 3 · Completo

**Objetivo:** todo lo que el diseño promete con dinero real: correcciones, saldo para mostrar, archivo de 5 años y la prueba diaria de que el dinero cuadra.
**Condición de salida:** las épicas 1 y 2 siguen en verde y la conciliación completa (H3.4) da cero después de un test que mezcla apuestas, pagos, perdedoras, correcciones, depósitos y retiros.
**Referencias:** [ADR-003](../../docs/decisions/003-saldo-negativo-por-correcciones.md), [ADR-004](../../docs/decisions/004-liquidacion-idempotente-y-correcciones.md), [data-and-events.md](../../docs/data-and-events.md)

---

## H3.1 · Correcciones de resultados

**Al terminar:** un resultado corregido después de pagar mueve solo la diferencia y deja rastro de por qué.

**Criterios de aceptación**
1. Ganó → perdió: se descuenta lo pagado; si el usuario ya lo gastó, el saldo queda negativo y no puede apostar ni retirar.
2. Perdió → ganó y anulada → ganó: se paga la diferencia exacta.
3. Una corrección nunca deja la apuesta en un estado abierto.
4. Dos correcciones seguidas (V1 → V2 → V3) dejan el saldo como si solo hubiera existido V3.
5. Pasadas las 24 h hábiles del primer resultado, la corrección no mueve dinero hasta que una persona la apruebe.

**Subtareas**
- **S3.1.1 Qué apuestas cambian.** Flujo separado de la liquidación normal, con logs, métricas y alertas propios; usa la regla de pago de S2.6.1 para encontrar solo las apuestas que cambian. *Hecho cuando:* las que no cambian no reciben comando. *Aviso:* no reutilizar el flujo normal ni volver la apuesta a `ACEPTADA`.
- **S3.1.2 Comando de corrección.** Clave `correccion:{apuesta}:{versión anterior}:{versión nueva}`; en una transacción: mueve la diferencia, salta al estado nuevo, inserta en `correcciones`, emite `ApuestaReliquidada` y `SaldoAjustado`. *Hecho cuando:* criterios 1 a 4, con un test de propiedades para el 4 (cualquier secuencia de versiones).
- **S3.1.3 Aprobación manual.** Correcciones fuera de plazo quedan pendientes con alerta, y un endpoint interno las aprueba. *Hecho cuando:* criterio 5.

## H3.2 · Saldo para mostrar

**Al terminar:** el saldo se lee desde Redis, sin cargar las particiones.

**Criterios de aceptación**
1. Después de un movimiento, Redis refleja el saldo nuevo en menos de 1 s.
2. Redis caído: la lectura responde desde la réplica de la partición, con límite de tasa.

**Subtareas**
- **S3.2.1 Consumidor y lectura.** Consumidor de eventos de billetera que actualiza Redis; lectura con fallback a la réplica. *Hecho cuando:* criterios 1 y 2. *Aviso:* Redis nunca se usa para aprobar una apuesta o un retiro.

## H3.3 · Totales de la casa, archivo y limpieza

**Al terminar:** reportes de la casa, archivo inmutable de 5 años y tablas que no crecen sin control.

**Criterios de aceptación**
1. `totales_casa` se actualiza cada pocos segundos y coincide con la suma de los movimientos de cada cuenta de la casa.
2. Cada día queda en el archivo un archivo por partición con sus movimientos y eventos, comprimido.
3. Claves de idempotencia de más de 15 días, resultados recibidos de más de 30, bandeja publicada de más de 3 y meses de movimientos de más de 12 (ya archivados) se eliminan.
4. Nunca se elimina algo que no esté archivado.

**Subtareas**
- **S3.3.1 Totales de la casa.** Job de suma por cuenta de la casa. *Hecho cuando:* criterio 1.
- **S3.3.2 Archivo diario.** A una carpeta local (S3 con Object Lock en producción). *Hecho cuando:* criterio 2.
- **S3.3.3 Limpieza.** Un job por tabla; los movimientos y la bandeja, soltando divisiones enteras por fecha. *Hecho cuando:* criterios 3 y 4.

## H3.4 · Conciliación completa

**Al terminar:** la prueba diaria de que el dinero cuadra, con las cinco verificaciones de [data-and-events.md §1](../../docs/data-and-events.md).

**Criterios de aceptación**
1. Con datos sanos, las cinco verificaciones dan cero.
2. Romper los datos a propósito (un `saldo`, una apuesta abierta sin su reserva, un depósito que el proveedor no reporta, un evento archivado sin su movimiento) se detecta, y el reporte dice cuál y dónde.
3. Corre sobre una partición con 10 millones de movimientos (más de 3 días de una partición) en menos de 10 minutos, usando la réplica. En local es una referencia; el número real se confirma en H4.1.

**Subtareas**
- **S3.4.1 Apuestas en juego.** Verificación 3: la suma de "apuestas en juego" es igual a la suma de los montos de las apuestas abiertas (definición en las reglas). *Hecho cuando:* criterios 1 y 2 para esta verificación.
- **S3.4.2 Proveedor y archivo.** Verificaciones 4 y 5, contra un reporte simulado del proveedor y el archivo. *Hecho cuando:* criterios 1 y 2 para estas verificaciones.
- **S3.4.3 Rendimiento y alerta.** Corrida sobre la réplica y alerta a la guardia ante cualquier diferencia. *Hecho cuando:* criterio 3.
