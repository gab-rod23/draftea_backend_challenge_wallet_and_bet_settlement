# Notas sobre el uso de IA

**Dónde la IA se equivocó o se quedó corta**  
- **Números sin respaldo:** 72 h para corregir sin revisión, 300 apuestas/s y 180 h/mes en vivo, sin base (uno era un ejemplo suyo convertido en dato).
- **Errores de diseño:** una fila de la casa actualizada en cada apuesta y una verificación inútil (con partida doble, la suma siempre es cero).
- **Supuestos cómodos y a la ligera:** sin espera en vivo, el p99 era trivial (ADR-002); Kafka "más caro" que SQS (ADR-007); DynamoDB descartada sin análisis; un sistema nuevo cuando 3 millones de usuarios implican uno existente (G12).
- **Sobrediseño y extensión:** combinadas y bonos no pedidos (ADR-005); contó 500 palabras por página y en GitHub ocupaban hasta el doble.

**Qué corregimos y por qué**  
- **Liquidación:** rechazamos su diseño por "estado deseado", difícil de auditar, por uno propio; la IA aportó guardar la clave en la misma transacción que el pago.
- **Perdedoras y correcciones:** un SUM por tanda en vez de un comando por apuesta; correcciones en un flujo separado.
- **Esquemas:** ampliar el mismo aviso en vez de `v1` y `v2` en paralelo.
- **Cuota y particiones:** confirmar cualquier cambio de cuota; 4 particiones en vez de 8, con asignación en una tabla.
- **Tres aplicaciones** con módulos separados en el código (ADR-008).
- **Operación:** escalado al 30% de uso, canario en partidos moderados, sincronización desde el principio en la migración, 12 meses de historial, guardia que escala.

**Propuestas nuestras que la IA objetó, y aceptamos**  
- **Proxy que escribe en dos bases:** cada base puede aceptar apuestas distintas (ADR-001).
- **Un solo servidor:** no aguanta el pico.
- **Job cada 30–60 min:** incumple los 5 min.
- **Apuestas mixtas armadas en el frontend:** una app alterada crearía dinero.

**Qué verificamos y cómo**  
- **Contra el enunciado:** solo apuestas simples, un único saldo y el 99.95% "durante eventos en vivo"; las tres cambiaron decisiones.
- **Con datos reales:** agendas de MÃ©xico y promedios de goles: ~480 h/mes en vivo, ~520 apuestas/s (G11).
- **ExtensiÃ³n y enlaces:** pÃ¡ginas medidas en GitHub ya renderizadas; enlaces revisados con un script.
- **Transcripciones:** completas; Ãºnico cambio, el email del usuario reemplazado por `[email omitido]`, verificado archivo por archivo.
- **Pendiente:** el tamaÃ±o de la base y la concurrencia del saldo, con prueba de carga y un test que intente romperla.
