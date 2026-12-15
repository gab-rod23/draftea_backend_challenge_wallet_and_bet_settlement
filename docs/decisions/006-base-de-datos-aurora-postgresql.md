# ADR-006: Base de datos: Aurora PostgreSQL

**Estado:** aceptada · **Relacionada con:** ADR-001, ADR-004

## Contexto
Cada apuesta o pago cambia en una sola transacción el saldo, el movimiento, la apuesta y la marca de idempotencia (ADR-004). Hacen falta escrituras condicionales para que dos apuestas simultáneas no superen el saldo, copia síncrona y relevo automático (ADR-001), consultas de auditoría y conciliación para el regulador, y un lock no bloqueante (`SKIP LOCKED`) para el orquestador de liquidación. Todo se prueba en local con Docker; el lenguaje es Go y la nube, AWS.

## Opciones consideradas
1. **RDS PostgreSQL Multi-AZ.** Mismo motor, más barata y con Docker en local. Pero el relevo tarda de 60 a 120 s, y si cae el respaldo el principal sigue solo: lo que se escriba en ese lapso puede perderse.
2. **DynamoDB.** La alternativa más fuerte: tiene transacciones y escrituras condicionales, y se particiona sola, lo que eliminaría nuestras 4 particiones. En contra: no hay SQL libre para auditoría y conciliación (habría que exportar los datos a otro sistema) y no tiene `SKIP LOCKED` (el lock se arma a mano con escrituras condicionales).
3. **MySQL en RDS.** Cumple los requisitos, pero no aporta nada frente a PostgreSQL y su relevo es igual de lento que el de la opción 1.
4. **SQL distribuido (CockroachDB, YugabyteDB, Aurora DSQL).** Se particiona solo, con copias síncronas y relevo en segundos. En contra: cada escritura se acuerda entre zonas (más latencia), la compatibilidad con PostgreSQL es parcial, y CockroachDB y YugabyteDB no son servicios nativos de AWS.
5. **Aurora PostgreSQL.** Elegida.

## Decisión
- **Aurora PostgreSQL**, un clúster por cada una de las 4 particiones del ADR-001 (principal más respaldo).
- **Relevo de unos 30 s**, frente a 60-120 s de RDS: más margen para el 99.95% (unos 14 min de caída al mes).
- **Los datos se guardan en 6 copias en 3 zonas**, en el almacenamiento y no en el respaldo: si cae el respaldo no hay riesgo de pérdida de datos.
- **Compatible con PostgreSQL:** en local se usa la imagen normal de PostgreSQL en Docker, con transacciones, escrituras condicionales y `SKIP LOCKED`.

## Qué sacrificamos
- **Costo (aproximado, a verificar en la calculadora de AWS):** entre 20% y 50% más que RDS PostgreSQL.
- Conviene el modo **I/O-Optimized**, porque el sistema escribe mucho: se paga más por instancia, pero no por cada operación de lectura o escritura.
- Seguimos operando 4 particiones a mano (asignación de usuarios, mudanzas, totales de la casa).

## Qué nos haría cambiar de opinión
- Que manejar las 4 particiones resulte muy costoso para el equipo de 6 personas: DynamoDB o SQL distribuido pasarían al frente, porque se particionan solos.
