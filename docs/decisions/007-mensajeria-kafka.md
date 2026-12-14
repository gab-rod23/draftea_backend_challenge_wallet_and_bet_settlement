# ADR-007: Colas y eventos con Kafka

**Estado:** aceptada · **Relacionada con:** ADR-004

## Contexto
Hay tres flujos de mensajes: resultados del proveedor hacia la liquidación, pagos del orquestador hacia la billetera, y eventos hacia los equipos consumidores (notificaciones, bonos, riesgo, analítica, regulatorio). Se necesita orden por clave (usuario o mercado), que varios equipos lean los mismos mensajes, que puedan volver a leerlos tras una caída, y probar todo en local con Docker. El volumen estimado es de unos 10 mil millones de mensajes al mes.

## Opciones consideradas
1. **SQS.** Simple y barata con poco volumen. Borra el mensaje al leerlo (no se puede releer), el orden por clave tiene límites, y cobra por mensaje.
2. **SQS + SNS.** SNS reparte cada mensaje a una cola por equipo. Resuelve los varios lectores, pero sigue sin relectura y multiplica el cobro por mensaje por cada equipo.
3. **Kafka administrado (Amazon MSK).** Elegida.

## Decisión
- **Kafka (MSK)** para los tres flujos; Kafka en Docker para pruebas locales.
- La clave de cada mensaje define el orden: el id de usuario para pagos y eventos de billetera, el id de mercado para resultados.
- Los mensajes se conservan unos días para que cada equipo pueda releerlos; el archivo de largo plazo va a S3.

## Qué sacrificamos
- Kafka es más complejo de operar que SQS; MSK reduce esa carga, pero el equipo tiene que entender particiones, grupos de consumidores y retención.
- Costo fijo por servidores encendidos, aunque haya poco tráfico.

## Costo (aproximado, a verificar en la calculadora de AWS)
- SQS + SNS cobra por mensaje: con unos 10 mil millones al mes y unos 5 equipos lectores, da varios miles de dólares al mes, y decenas de miles sin agrupar mensajes.
- MSK cobra por servidor: unos 3 servidores medianos más almacenamiento para una semana da alrededor de 2 a 3 mil dólares al mes, casi sin cambiar si crece el volumen.
- Con el volumen de Draftea, Kafka probablemente sea más barato. Con poco volumen, ganaría SQS.

## Qué nos haría cambiar de opinión
- Que el volumen real sea mucho menor al estimado: SQS sería más barata y simple.
- Que el equipo no pueda sostener la operación de Kafka.
