# Épica 2 · Apostar y cobrar

**Objetivo:** el recorrido de punta a punta (el MVP): un usuario apuesta, llega el resultado, la ganadora cobra y la perdedora se cierra. Todavía no se puede lanzar: faltan correcciones y conciliación completa (épica 3).
**Condición de salida:** la épica 1 sigue en verde; un test de punta a punta (apuesta → resultado → pago) pasa, y la conciliación básica da cero al terminar.
**Referencias:** [architecture.md §3–5](../../docs/architecture.md), [ADR-002](../../docs/decisions/002-cambio-de-cuota-y-aceptacion-en-vivo.md), [ADR-004](../../docs/decisions/004-liquidacion-idempotente-y-correcciones.md), [contrato-de-eventos.md](../contrato-de-eventos.md)

---

## H2.1 · Cuotas en memoria

**Al terminar:** cada instancia de la App 1 conoce cuotas y mercados sin consultar otro servicio al apostar.

**Criterios de aceptación**
1. Una cuota nueva del proveedor llega a la memoria de todas las instancias en menos de 1 s.
2. Un mercado suspendido se refleja en memoria en menos de 1 s.

**Subtareas**
- **S2.1.1 Ingreso de cuotas.** Adaptador del proveedor (simulado) que publica cuotas y estados de mercado en Kafka. *Hecho cuando:* los mensajes llegan a Kafka con clave = mercado.
- **S2.1.2 Copia en memoria.** Consumidor en la App 1 que mantiene cuotas y mercados. *Hecho cuando:* criterios 1 y 2.

## H2.2 · Apuesta prepartido

**Al terminar:** un usuario apuesta a un mercado prepartido con la cuota vigente.

**Criterios de aceptación**
1. Dos apuestas simultáneas que juntas superan el saldo: una aceptada y la otra rechazada por saldo.
2. El mismo pedido repetido (timeout del cliente) devuelve la misma apuesta; nunca se crean dos.
3. Dos usuarios con el mismo código de la app crean apuestas distintas.
4. Mercado suspendido o cerrado: rechazada sin tocar el saldo.

**Subtareas**
- **S2.2.1 Tabla y estados.** `apuestas` según el esquema, con el índice parcial de abiertas. *Hecho cuando:* la migración se aplica en las 4 particiones.
- **S2.2.2 `POST /apuestas`.** Mercado, selección, cuota vista, monto y código de la app; clave `apuesta:{usuario}:{código}`; descuento por `Aplicar` (H1.3). *Hecho cuando:* criterios 1 a 4. *Aviso:* el camino de la apuesta no hace llamadas de red fuera de su partición.

## H2.3 · Cambio de cuota

**Al terminar:** si la cuota cambió, el usuario decide.

**Criterios de aceptación**
1. Cuota distinta (mejor o peor) sin aceptación automática: apuesta pendiente a la cuota nueva, con el monto reservado.
2. Sin respuesta en el plazo (10 s por defecto, configurable) o si la cuota vuelve a cambiar: rechazada y monto liberado.
3. Confirmación y vencimiento simultáneos: gana el primero; el monto nunca se libera y se apuesta a la vez.
4. Con "aceptar cambios automáticamente", la apuesta se acepta a la cuota nueva sin preguntar.

**Subtareas**
- **S2.3.1 Pendiente y confirmación.** Estado pendiente con reserva y `POST /apuestas/{id}/confirmar`. *Hecho cuando:* criterio 1.
- **S2.3.2 Vencimiento.** Proceso que toma pendientes con `vence_en` pasado (`SKIP LOCKED`). *Hecho cuando:* criterios 2 y 3.
- **S2.3.3 Aceptación automática.** Preferencia del usuario. *Hecho cuando:* criterio 4.

## H2.4 · Espera de revisión en vivo

**Al terminar:** las apuestas en vivo esperan unos segundos antes de quedar aceptadas.

**Criterios de aceptación**
1. Apuesta en vivo: queda en revisión con el monto reservado y la respuesta llega en p99 < 400 ms.
2. Sin novedades al terminar la espera: aceptada.
3. Mercado suspendido durante la espera: rechazada y monto devuelto.
4. La duración de la espera es configurable (pregunta abierta, C2).

**Subtareas**
- **S2.4.1 Espera y resolución.** Estado en revisión y el mismo proceso de vencimiento de S2.3.2. *Hecho cuando:* criterios 1 a 4.

## H2.5 · Eventos publicados

**Al terminar:** lo que pasa en las particiones y en el catálogo llega a Kafka en orden y sin perderse.

**Criterios de aceptación**
1. Los criterios de [contrato-de-eventos.md](../contrato-de-eventos.md).
2. Dos publicadores sobre la misma base: solo uno publica; si se mata, el otro toma el lock en menos de 15 s.
3. Un cambio de esquema que renombra o cambia un campo hace fallar la verificación de CI.

**Subtareas**
- **S2.5.1 Publicador.** Uno por cada partición y uno para el catálogo: lee en orden de `id`, envía, espera confirmación, marca `publicado_en`; lock de 10 s. *Hecho cuando:* criterios 1 y 2. *Aviso:* primero se envía y después se marca; agregar un test que mate el publicador entre las dos cosas.
- **S2.5.2 Control de esquemas.** Esquemas JSON en el repositorio y una verificación en CI que solo permite ampliar. *Hecho cuando:* criterio 3.

## H2.6 · Entrada de resultados

**Al terminar:** los resultados del proveedor entran sin duplicados ni desorden, y existe una única regla de "cuánto le corresponde a cada apuesta".

**Criterios de aceptación**
1. El mismo mensaje dos veces: un solo `ResultadoRecibido`.
2. Versión 2 y después versión 1: la 1 se descarta.
3. Tabla de casos de la regla de pago: gana, pierde, anulada, medio ganada, *dead heat* con 2 y 3 empatados, cuotas con redondeo hacia abajo.
4. Un tipo de resultado desconocido se rechaza con alerta; nunca se interpreta.

**Subtareas**
- **S2.6.1 Regla de pago.** En `dominio`, sin base, como tabla de casos. Una sola implementación, usada en H2.7, H2.8 y H3.1. *Hecho cuando:* criterios 3 y 4. *Aviso:* si un tipo de mercado no queda claro con G2 de assumptions.md, detenerse y preguntar.
- **S2.6.2 Webhook y descarte.** En una transacción del catálogo: descartar ids vistos y versiones viejas, guardar el resultado vigente, mercado en `PAGO_EN_PROCESO` y `ResultadoRecibido` en la bandeja del catálogo. Si el mercado ya está `PAGADO`, el aviso es de corrección (H3.1). *Hecho cuando:* criterios 1 y 2.

## H2.7 · Pago de ganadoras y anuladas

**Al terminar:** cada ganadora cobra y cada anulada recupera su monto exactamente una vez, aunque el proceso se caiga.

**Criterios de aceptación**
1. Cada comando entregado dos veces: cada apuesta se paga una vez.
2. Matar el orquestador después de enviar 300 de 500 comandos: en menos de 3 minutos todas quedan pagadas, ninguna dos veces.
3. Un comando que siempre falla va a la cola de fallidos sin frenar a los demás; reenviarlo después lo aplica una sola vez.
4. Al no quedar apuestas abiertas del mercado, queda `PAGADO` y se emite `MercadoLiquidado`.

**Subtareas**
- **S2.7.1 Comando de pago en la billetera.** Clave `liquidacion:{apuesta}:{versión}:{tipo}`; movimiento "apuestas en juego" → usuario, `retirable_desde`, estado `PAGADA` o `DEVUELTA`, evento `ApuestaLiquidada`. *Hecho cuando:* criterio 1.
- **S2.7.2 Orquestador por lotes.** Arranca con `ResultadoRecibido`; lotes de 500 (configurable; lo ajusta H4.1) con `SKIP LOCKED` y lock de 60 s; un comando por apuesta con clave de Kafka = usuario. *Hecho cuando:* criterio 2. *Aviso:* la App 2 nunca escribe saldos, solo envía comandos.
- **S2.7.3 Recuperación y fallidos.** 5 reintentos con espera creciente y después cola de fallidos con alerta; job cada 1 minuto para mercados sin avance; cierre del mercado. *Hecho cuando:* criterios 3 y 4.

## H2.8 · Cierre de perdedoras por tandas

**Al terminar:** las perdedoras de un mercado se cierran con pocas transacciones, en paralelo con las ganadoras.

**Criterios de aceptación**
1. 200 mil perdedoras en una partición se cierran en 40 transacciones de 5,000 (más una última que no encuentra nada).
2. El comando repetido o interrumpido a mitad de camino no cierra ninguna apuesta dos veces y la suma movida es exacta.
3. Una ganadora con el pago todavía en cola nunca se cierra como perdedora.
4. Cada perdedora tiene su `ApuestaLiquidada`, con `secuencia` creciente por usuario.

**Subtareas**
- **S2.8.1 Comando por partición.** El orquestador envía "cerrar perdedoras del mercado M, versión V" a cada partición, junto con los comandos de ganadoras. *Hecho cuando:* el comando llega una vez por partición.
- **S2.8.2 Tandas en la billetera.** Por tanda, en una transacción: `UPDATE … SET estado = 'PERDIDA' … RETURNING monto` sobre abiertas que no ganaron y no están anuladas; un asiento agregado con la suma (referencia `mercado:versión:tanda`); `INSERT … SELECT` de los eventos. Repetir hasta una tanda vacía. *Hecho cuando:* criterios 1 a 4. *Aviso:* consultas sobre el conjunto, nunca apuesta por apuesta desde Go; el filtro es "no ganó y no está anulada", no "no está pagada".
