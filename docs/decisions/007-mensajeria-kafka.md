# ADR-007: Colas y eventos con Kafka

**Estado:** aceptada · **Relacionada con:** ADR-004

**Contexto**  
Tres flujos: resultados hacia la liquidación, pagos hacia la billetera y eventos hacia otros equipos. Se necesita orden por clave, varios lectores, relectura tras una caída y pruebas locales con Docker. Volumen: ~10 mil millones de mensajes al mes.

**Opciones consideradas**  
1. **SQS:** simple, pero borra el mensaje al leerlo, limita el orden por clave y cobra por mensaje.
2. **SQS + SNS:** resuelve los varios lectores, pero sin relectura y multiplicando el cobro por equipo.
3. **Kafka administrado (MSK).** Elegida.

**Decisión**  
- **Kafka (MSK)** para los tres flujos; Kafka en Docker en local.
- La clave define el orden: usuario para pagos y eventos, mercado para resultados.
- 7 días de retención para releer; el archivo largo va a S3.

**Qué sacrificamos**  
- Más complejo de operar que SQS: particiones, grupos de consumidores y retención.
- Costo fijo aunque haya poco tráfico.

**Costo (a verificar)**  
SQS + SNS cobra por mensaje: con ~5 equipos lectores, varios miles de dólares al mes, y decenas de miles sin agrupar mensajes. MSK cobra por servidor: ~USD 2,500 al mes, casi fijo aunque crezca el volumen. Con poco volumen, ganaría SQS.

**Qué nos haría cambiar de opinión**  
- Que el volumen real sea mucho menor al estimado: SQS sería más barata y simple.
- Que el equipo no pueda sostener la operación de Kafka.
