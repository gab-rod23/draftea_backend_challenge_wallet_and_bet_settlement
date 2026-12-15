# ADR-006: Base de datos: Aurora PostgreSQL

**Estado:** aceptada · **Relacionada con:** ADR-001, ADR-004

**Contexto**  
Cada apuesta o pago cambia en una transacción saldo, movimiento, apuesta y clave de idempotencia (ADR-004). Hacen falta escrituras condicionales, copia síncrona con relevo automático (ADR-001), SQL para auditoría y conciliación, y `SKIP LOCKED` para el orquestador. Todo se prueba en local con Docker.

**Opciones consideradas**  
1. **RDS PostgreSQL Multi-AZ:** más barata, pero relevo de 60 a 120 s, y si cae el respaldo lo escrito en ese lapso puede perderse.
2. **DynamoDB:** la más fuerte; transacciones y escrituras condicionales, y se particiona sola. En contra: sin SQL libre para auditoría ni `SKIP LOCKED`.
3. **MySQL en RDS:** no aporta nada frente a PostgreSQL.
4. **SQL distribuido (CockroachDB, YugabyteDB, Aurora DSQL):** se particiona solo, pero cada escritura se acuerda entre zonas y la compatibilidad es parcial.
5. **Aurora PostgreSQL.** Elegida.

**Decisión**  
- **Aurora PostgreSQL**, un clúster por partición (ADR-001).
- **Relevo de ~30 s**: más margen para los ~14 min de caída al mes.
- **6 copias en 3 zonas**, en el almacenamiento: si cae el respaldo no se pierden datos.
- **Compatible con PostgreSQL:** en local, la imagen normal en Docker.

**Qué sacrificamos**  
- **Costo:** entre 20% y 50% más que RDS (a verificar). Modo **I/O-Optimized**, porque el sistema escribe mucho.
- Seguimos operando 4 particiones a mano.

**Qué nos haría cambiar de opinión**  
- Que operar las 4 particiones sea demasiado para 6 personas: DynamoDB o SQL distribuido, que se particionan solos.
