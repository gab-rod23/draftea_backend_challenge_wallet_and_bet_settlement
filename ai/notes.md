# Notas sobre el uso de IA

**Dónde la IA se equivocó o se quedó corta**  
- **Números sin respaldo:** 72 h para corregir sin revisión, 300 apuestas/s, 180 h/mes en vivo (uno era un ejemplo suyo vuelto dato).
- **Errores de diseño:** una fila de la casa actualizada en cada apuesta; una verificación que con partida doble siempre da cero.
- **Supuestos cómodos:** sin espera en vivo, el p99 era trivial (ADR-002); Kafka "más caro" que SQS (ADR-007); DynamoDB descartada sin análisis; un sistema nuevo cuando 3 millones de usuarios implican uno existente (G12).
- **Sobrediseño y extensión:** combinadas y bonos no pedidos (ADR-005); midió páginas por palabras (en GitHub ocupaban hasta el doble) y al recortar sacó esquemas que el enunciado pide.
- **Specs con huecos:** 8 en la revisión, como "apuesta abierta" sin definir (la conciliación fallaría a diario) y una bandeja de salida faltante.

**Qué corregimos y por qué**  
- **Liquidación:** rechazamos su diseño por "estado deseado", difícil de auditar; la IA aportó guardar la clave en la misma transacción que el pago.
- **Perdedoras, correcciones y esquemas:** un SUM por tanda en vez de un comando por apuesta; correcciones en un flujo separado; ampliar el mismo aviso en vez de `v1` y `v2`.
- **Cuota y particiones:** confirmar cualquier cambio de cuota; 4 particiones en vez de 8, con asignación en una tabla.
- **Tres aplicaciones** con módulos separados (ADR-008).
- **Operación:** escalado al 30%, canario en partidos moderados, migración sincronizada desde el inicio, 12 meses de historial, guardia que escala.
- **Specs:** épicas, historias y subtareas en vez de 11 tareas; CI que bloquea la mezcla y `main` protegida; cobertura mínima del 80% (la IA proponía no fijar un número).

**Propuestas nuestras que la IA objetó, y aceptamos**  
- **Proxy que escribe en dos bases:** cada base puede aceptar apuestas distintas (ADR-001).
- **Un solo servidor y un job cada 30–60 min:** no aguantan el pico ni los 5 min.
- **Apuestas mixtas armadas en el frontend:** una app alterada crearía dinero.

**Qué verificamos y cómo**  
- **Contra el enunciado:** apuestas simples, un único saldo y el 99.95% "durante eventos en vivo" cambiaron decisiones.
- **Con datos reales:** agendas de México y promedios de goles: ~480 h/mes en vivo, ~520 apuestas/s (G11).
- **Extensión y enlaces:** páginas medidas en GitHub ya renderizadas; enlaces revisados con un script.
- **Transcripciones:** completas; solo se tapó el email del usuario (`[email omitido]`), verificado archivo por archivo.
- **Pendiente:** tamaño de la base y concurrencia del saldo: prueba de carga y un test que intente romperla.
