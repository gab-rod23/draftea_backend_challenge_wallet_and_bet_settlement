# Notas sobre el uso de IA

El detalle de cada discusión está en las transcripciones y en los ADRs.

## Dónde la IA se equivocó o se quedó corta

- **Números sin respaldo:** 72 h para corregir sin revisión, 300 apuestas/s de promedio y 180 h/mes en vivo (un ejemplo suyo que se propagó como dato). Al preguntarle el origen, admitió que no tenían base.
- **Errores de diseño propios:** cada apuesta actualizaba el saldo de la casa, una fila por la que todas harían fila (lo notó al justificar el tamaño de la base); y una verificación inútil (con partida doble, la suma de todas las cuentas siempre es cero).
- **Supuestos cómodos:** asumió que no había espera en vivo, lo que hacía trivial el p99 de 400 ms ([ADR-002](../docs/decisions/002-cambio-de-cuota-y-aceptacion-en-vivo.md)).
- **Afirmaciones a la ligera:** dijo que Kafka era más caro que SQS; contra SQS + SNS y con nuestro volumen, probablemente no ([ADR-007](../docs/decisions/007-mensajeria-kafka.md)). Descartó DynamoDB sin analizarla.
- **Sobrediseño:** preparar el modelo para combinadas y bonos, que el enunciado no pide ([ADR-005](../docs/decisions/005-alcance-apuestas-simples-y-bonos-fuera.md)).
- **Extensión mal medida:** dio los documentos por "cerca del límite" contando 500 palabras por página; renderizados en GitHub ocupan entre 1.5 y 1.9 veces más.
- **Supuesto mal planteado:** asumió un sistema nuevo; con 3 millones de usuarios, se reemplaza una billetera existente (G12).

## Qué corregimos y por qué

- **Liquidación:** rechazamos su diseño por "estado deseado", difícil de explicar y auditar, por uno propio (colas, estado por mercado y por apuesta, pagos idempotentes). La IA aportó guardar la clave en la misma transacción que el pago.
- **Perdedoras:** en vez de un comando por apuesta, cerrarlas con un SUM. La IA agregó tandas, la condición "no ganó y no está anulada" y el proceso en paralelo con las ganadoras.
- **Correcciones:** en vez de devolver la apuesta a "aceptada", un flujo separado con logs propios; además evita que parezca abierta.
- **Cambios de esquema:** en vez de `v1` y `v2` en paralelo, ampliar el mismo aviso y dar plazo. La IA agregó no cambiar nunca el significado de un campo.
- **Cambio de cuota:** confirmación ante cualquier cambio, no aceptar en silencio si mejora.
- **Particiones:** 4 en vez de 8, por costo; asignación al azar en una tabla para poder mudar usuarios.
- **Tres aplicaciones:** agrupar rompe la responsabilidad única; se mantiene en el código y se separa si las métricas lo justifican ([ADR-008](../docs/decisions/008-tres-aplicaciones-desplegables.md)).
- **Clave de idempotencia:** la arma el servidor con el código de la app y el id del usuario.
- **Escalado y despliegues:** uso objetivo de 30% en vez de escalar antes de cada partido; canario en partidos moderados, no en calma, para que los errores de carga aparezcan con el 5%.
- **Migración:** sincronizar las bases desde el principio, además de mudar por grupos. La IA agregó que escriba un solo sistema por usuario.
- **Historial y guardia:** 12 meses en la base (no 3), con la base más barata como optimización futura; guardia que convoca al equipo y escala.

## Propuestas nuestras que la IA objetó, y aceptamos la objeción

- **Proxy que escribe en dos bases:** cada base puede aceptar apuestas distintas ([ADR-001](../docs/decisions/001-particionado-y-alta-disponibilidad-del-saldo.md)).
- **Un solo servidor:** no aguanta el pico ni puede crecer.
- **Job de recuperación cada 30–60 min:** incumple los 5 min; quedó cada 1 min, como respaldo del aviso inmediato.
- **Apuestas mixtas armadas en el frontend:** una app alterada crearía dinero.

## Qué verificamos y cómo

- **Contra el enunciado:** releímos que solo describe apuestas simples, un único saldo y el 99.95% "durante eventos en vivo". Las tres cambiaron decisiones.
- **Con datos reales:** le pedimos buscar agendas deportivas de México y promedios de goles. Resultado: eventos de 07:00 a medianoche (~480 h/mes, ~14 min de presupuesto), ~5 min de ráfagas por día y ~520 apuestas/s (G11).
- **Pendiente:** el tamaño de la base (8 vCPU) no tiene medición: lo fija la prueba de carga. La concurrencia del saldo, con un test que intente romperla.
