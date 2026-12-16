# Notas sobre el uso de IA

**Dónde la IA se equivocó o se quedó corta**  
- **Números sin respaldo:** 72 h para corregir sin revisión, 300 apuestas/s, 180 h/mes en vivo (uno era un ejemplo suyo vuelto dato).
- **Errores de diseño:** una fila de la casa actualizada en cada apuesta; una verificación que con partida doble siempre da cero.
- **Supuestos cómodos:** p99 trivial sin espera en vivo (ADR-002); Kafka "más caro" que SQS; DynamoDB descartada sin análisis; un sistema nuevo pese a 3 millones de usuarios (G12).
- **Sobrediseño y extensión:** combinadas y bonos no pedidos; páginas medidas por palabras; al recortar sacó esquemas que el enunciado pide.
- **Specs:** 8 huecos, como "apuesta abierta" sin definir (la conciliación fallaría a diario).

**Qué corregimos y por qué**  
- **Liquidación:** su diseño por "estado deseado" era difícil de auditar; la IA aportó guardar la clave en la misma transacción que el pago.
- **Perdedoras, correcciones y esquemas:** un SUM por tanda; correcciones en un flujo separado; ampliar el aviso en vez de `v1` y `v2`.
- **Cuota y particiones:** confirmar todo cambio de cuota; 4 particiones con asignación en una tabla.
- **Arquitectura y operación:** tres aplicaciones (ADR-008), escalado al 30%, canario en partidos moderados, migración sincronizada desde el inicio, 12 meses de historial.
- **Specs:** épicas, historias y subtareas; CI que bloquea la mezcla y `main` protegida; cobertura mínima del 80% (la IA proponía no fijar un número).

**Propuestas nuestras que la IA objetó, y aceptamos**  
- **Proxy que escribe en dos bases:** cada base aceptaría apuestas distintas (ADR-001).
- **Un solo servidor y un job cada 30–60 min:** no aguantan el pico ni los 5 min.
- **Apuestas mixtas armadas en el frontend:** una app alterada crearía dinero.

**Qué verificamos y cómo**  
- **Enunciado y datos reales:** apuestas simples, un único saldo y el 99.95% "en vivo" cambiaron decisiones; agendas de México y goles dieron ~480 h/mes y ~520 apuestas/s.
- **Extensión y enlaces:** páginas medidas en GitHub renderizado; enlaces revisados con un script.
- **Transcripciones:** completas; solo se tapó el email del usuario (`[email omitido]`).
- **Con código ([src/](../src/README.md)):** 600 pedidos repetidos y a la vez: el saldo siempre cuadró, pero verificar la clave antes del bloqueo, como decía el spec de la IA, devolvía error a 46 reintentos; corregido. Pendiente: capacidad, con prueba de carga.
