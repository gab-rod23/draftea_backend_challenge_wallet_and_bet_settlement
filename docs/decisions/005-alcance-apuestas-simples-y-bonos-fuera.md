# ADR-005: Alcance: solo apuestas simples y bonos fuera

**Estado:** aceptada · **Supuestos relacionados:** G1, G7

## Contexto
El enunciado describe apuestas "a una selección" que se liquidan "por mercado", y dice que "cada usuario tiene un saldo". Los bonos aparecen solo como un equipo que reacciona a nuestros eventos, cuyo sistema no diseñamos. En México las apuestas combinadas y las promociones son comunes, así que su ausencia es un hueco.

**Criterio:** si una funcionalidad está acordada como entrega posterior, conviene preparar el modelo; si la especificación ni la menciona, no se prepara.

## Opciones consideradas: apuestas combinadas
1. **Solo simples, con el modelo más simple** (una selección por apuesta). Elegida.
2. **Solo simples, con un modelo de "apuesta + lista de selecciones"**, listo para combinadas. Prepara algo que no se pidió.
3. **Construir combinadas.** No entra en el tiempo y no se pide.

## Opciones consideradas: bonos
1. **Saldo de bono en nuestra billetera**, no retirable, elegible al apostar. Válida, pero diseña algo que no se pidió.
2. **El frontend arma la apuesta mixta y solo avisamos al equipo de bonos.** Descartada: nadie verifica que el bono exista (una app alterada crearía dinero) y el mismo bono podría usarse en dos apuestas antes de que lo descuenten.
3. **La apuesta queda pendiente hasta que el equipo de bonos verifica y reserva el bono;** ellos nos indican cuánto acreditar de la ganancia de esa parte. Válida, a costa de depender de su sistema para aceptar y liquidar.
4. **Bonos fuera: solo les enviamos eventos.** Elegida.

## Decisión
- Solo apuestas simples, con una selección por apuesta.
- La billetera solo maneja saldo propio. Al equipo de bonos le enviamos eventos (depósitos, apuestas, liquidaciones) con garantías de entrega y orden.
- Si Draftea confirma que se puede apostar con bono, usaríamos la opción 3. Reglas ya definidas: la ganancia va al saldo propio; del monto apostado solo se devuelve la parte propia; una anulación devuelve cada parte a su saldo; el vencimiento lo decide el equipo de bonos.

## Qué sacrificamos
- Agregar combinadas obliga a migrar el modelo de apuestas y la liquidación.
- No se puede apostar con bono.

## Qué nos haría cambiar de opinión
- Que Draftea confirme combinadas en su hoja de ruta.
- Que se pueda apostar con bono.
