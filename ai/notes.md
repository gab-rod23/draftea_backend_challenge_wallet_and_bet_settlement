# Notas sobre el uso de IA

El detalle de cada discusión está en las transcripciones y en los ADRs.

## Dónde la IA se equivocó o se quedó corta

- **Supuestos cómodos.** Asumió que no había espera de revisión en vivo, lo que hacía trivial cumplir el p99 de 400 ms. Lo descartamos por irreal. ([ADR-002](../docs/decisions/002-cambio-de-cuota-y-aceptacion-en-vivo.md))
- **Números sin respaldo.** Propuso 72 h para aceptar correcciones automáticas. Al pedirle el fundamento, admitió que era una estimación conservadora. Quedó en 24 h hábiles. ([ADR-004](../docs/decisions/004-liquidacion-idempotente-y-correcciones.md))
- **Sobrediseño.** Propuso preparar el modelo para apuestas combinadas y cuentas con tipo para bonos, que el enunciado no pide. ([ADR-005](../docs/decisions/005-alcance-apuestas-simples-y-bonos-fuera.md))
- **Explicaciones difíciles de seguir.** Su propuesta de liquidar por "estado deseado" era correcta pero difícil de explicar y auditar; la reemplazamos por un diseño propio.
- **Interpretó mal una propuesta nuestra:** entendió que una cola reemplazaba a la idempotencia, cuando proponíamos usar ambas.

## Qué corregimos y por qué

- **Idioma:** la IA recomendó inglés; elegimos español porque cada línea se defiende en vivo.
- **C2, cambio de cuota:** la IA proponía aceptar en silencio si la cuota mejoraba. Decidimos pedir confirmación ante cualquier cambio, para que el usuario siempre sepa a qué precio apostó. Agregamos la opción de aceptar cambios automáticamente.
- **C1, cantidad de particiones:** la IA proponía 8. Bajamos a 4 por costo, verificando que el presupuesto de caída lo admite.
- **C1, asignación de usuarios:** la IA proponía una regla fija sobre el id. Decidimos asignar al azar al registrarse y guardarlo en una tabla, para poder mudar usuarios cambiando una fila.
- **G3, liquidación:** diseño propio (colas, estado por mercado y por apuesta, app de pagos idempotente, corrección como reversa más nuevo pago). La IA aportó guardar la clave de idempotencia en la misma transacción que el pago y la clave combinada.
- **G1, combinadas:** criterio propio para decidir cuándo preparar el modelo: solo si la funcionalidad está acordada como entrega futura.

## Propuestas nuestras que la IA objetó, y aceptamos la objeción

- **Proxy que escribe en dos bases:** dos apuestas concurrentes pueden quedar aceptadas distinto en cada base. ([ADR-001](../docs/decisions/001-particionado-y-alta-disponibilidad-del-saldo.md))
- **Volver al principal original fusionando con una cola:** obliga a decidir qué saldo es el correcto.
- **Un solo servidor:** el 99.95% se mide solo durante eventos en vivo (unos 5 min/mes de presupuesto) y queda al límite en el pico.
- **Job de recuperación cada 30-60 min:** incumple el límite de 5 min para liquidar; quedó cada 1 min.
- **Que el frontend arme apuestas mixtas con bono:** una app alterada crearía dinero y el mismo bono se podría usar dos veces.

## Qué verificamos y cómo

- **Contra el enunciado:** releímos el texto para confirmar que solo describe apuestas simples ("a una selección"), un único saldo ("cada usuario tiene un saldo") y que el 99.95% aplica "durante eventos en vivo". Las tres afirmaciones cambiaron decisiones.
- **Pendiente:** la capacidad de un servidor de base de datos (la IA estimó que aguanta varias veces su cuarta parte del pico, sin medirlo) se debe verificar con una prueba de carga. La concurrencia del saldo, con un test que intente romperla.
