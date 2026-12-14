# ADR-004: Liquidación idempotente y correcciones

**Estado:** aceptada · **Supuesto relacionado:** G3

## Contexto
El proveedor de resultados entrega al menos una vez, puede desordenar mensajes y corrige resultados ya enviados. Un mercado puede tener 500 mil apuestas abiertas: el 95% debe pagarse en 60 s y todas en 5 min. El proceso puede caerse a mitad de camino.

## Opciones consideradas
1. **Pagar cada vez que llega un mensaje.** Paga dos veces con un duplicado o un reproceso.
2. **Liquidar por "estado deseado":** pagar solo la diferencia entre lo que corresponde y lo ya pagado. Correcta, pero difícil de auditar y de explicar.
3. **Colas, estados e idempotencia, con corrección como reversa más nuevo pago.** Elegida.

## Decisión
- **Entrada:** los resultados entran a una cola. Se descartan duplicados por id de mensaje y versiones más viejas que la aplicada, usando como versión el timestamp del proveedor (único y creciente por mercado).
- **Orquestador:** estado por mercado (`PAGO EN PROCESO` → `PAGADO`) y por apuesta (`PENDIENTE` → `PAGADA`). Varias instancias trabajan el mismo mercado: cada una toma apuestas con un **lock no bloqueante con vencimiento**, y las demás saltan a la siguiente.
- **Pagos:** el orquestador los encola hacia la **app de pagos**, que es idempotente. La clave es **apuesta + versión del resultado + tipo (pago o reversa)**, y se guarda **en la misma transacción** que el movimiento de dinero. La cola entrega al menos una vez y la clave evita el doble pago.
- **Perdedoras:** no se manda un comando por apuesta. Un comando por partición hace que la billetera cierre en tandas de 5,000 las apuestas abiertas que no ganaron y no están anuladas, con un solo movimiento por tanda (la suma de sus montos) de "apuestas en juego" a "resultado de la casa". Se procesan en paralelo con ganadoras y anuladas.
- **Disparo:** al guardar el resultado de un mercado, la entrada deja en la misma transacción un aviso `ResultadoRecibido`, que arranca al orquestador por Kafka al instante.
- **Recuperación:** al arrancar y con un job **cada 1 minuto**, se retoman los mercados en `PAGO EN PROCESO` que no avanzan. Es la red de seguridad, no el disparador.
- **Corrección:** flujo separado de la liquidación normal, con logs y alertas propios. Solo procesa las apuestas que cambian de resultado; la billetera mueve la diferencia y cambia el estado directamente al nuevo, sin volver a un estado abierto, y lo registra en una tabla de correcciones. Se aplica sola hasta **24 h hábiles** después del primer resultado; después, alerta y revisión manual. Las decisiones oficiales posteriores al partido no cambian las apuestas.
- Cada partición liquida las apuestas de sus usuarios en paralelo (unas 125 mil por partición en el peor mercado).

## Qué sacrificamos
- Más piezas que operar: dos colas, un orquestador y un job.
- Una corrección genera dos movimientos (reversa y nuevo pago) en lugar de uno.
- Depender de que el proveedor numere los resultados de forma confiable.

## Qué nos haría cambiar de opinión
- Que el proveedor no garantice un timestamp único y creciente por mercado: exigir otra versión o pasar al "estado deseado".
- Mediciones que muestren que no se llega al 95% en 60 s: más instancias del orquestador o liquidación por lotes.
