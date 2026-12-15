# T07 · Liquidación de ganadoras y anuladas

**Depende de:** T04, T06 · **Módulos:** `internal/liquidacion`, `internal/billetera` · **Referencias:** [architecture.md §4–5](../../docs/architecture.md), [ADR-004](../../docs/decisions/004-liquidacion-idempotente-y-correcciones.md)

**Objetivo**  
Pagar o devolver cada apuesta exactamente una vez: 95% en 60 s y 100% en 5 min, aunque el proceso se caiga.

**Qué construir**
- Orquestador (App 2) que arranca con `ResultadoRecibido`: toma lotes de 500 apuestas ganadoras o anuladas con `SKIP LOCKED` y `lock_hasta = ahora + 60 s`, y envía un comando por apuesta a Kafka con clave de partición = usuario.
- Comando en la billetera: clave `liquidacion:{apuesta}:{versión}:{tipo}`; movimiento "apuestas en juego" → usuario, `retirable_desde` = ahora + N minutos, estado `PAGADA` o `DEVUELTA`, evento `ApuestaLiquidada`.
- Reintentos con espera creciente (5 intentos); después, cola de mensajes fallidos y alerta. Los demás comandos siguen.
- Job cada 1 minuto: mercados en `PAGO_EN_PROCESO` sin avance; al no quedar abiertas, mercado `PAGADO` y `MercadoLiquidado`.

**Criterios de aceptación**
1. Cada comando entregado dos veces: cada apuesta se paga una vez.
2. Matar el orquestador después de enviar 300 de 500 comandos: en menos de 3 minutos todas quedan pagadas, ninguna dos veces.
3. Un comando que siempre falla va a la cola de fallidos sin frenar a los demás; reenviarlo después lo aplica una sola vez.
4. Con 125 mil apuestas en una partición local, se informa el tiempo hasta el 95% (la meta se valida en T11).

**Fuera de alcance:** perdedoras (T08) y correcciones (T09).

**Prompt**
```text
Lee specs/reglas-y-salvaguardas.md, architecture.md §4 y §5, ADR-004 y esta tarea.
La App 2 nunca escribe saldos: solo envía comandos. Usa la regla de pago de
internal/resultados/dominio; no la copies.
```
