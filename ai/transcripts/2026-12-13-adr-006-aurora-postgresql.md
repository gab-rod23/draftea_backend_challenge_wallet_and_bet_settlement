# SesiÃ³n aparte: escritura del ADR-006 Aurora PostgreSQL (13/12)

Versión legible generada automáticamente desde el export de la app (`2026-12-13-adr-006-aurora-postgresql.zip` es el original completo). Incluye los mensajes del usuario y las respuestas de Claude; las llamadas a herramientas aparecen como una línea con 🔧 y su resultado está solo en el zip. El razonamiento interno no se incluye. Único cambio respecto del original: el email del usuario reemplazado por `[email omitido]`. Horas en UTC.

## 🧑 Usuario · 2026-12-13 22:45

> *Texto pegado:*
>
> 
> Contexto: estoy resolviendo el reto técnico de Draftea (diseño de billetera y liquidación de apuestas). El repositorio está en la carpeta repo/, rama docs/assumptions. Todos los documentos se escriben en español, con explicaciones simples.
> 
> Tarea: completá el archivo repo/docs/decisions/006-base-de-datos-aurora-postgresql.md. Ya tiene los títulos de las secciones; no los cambies.
> 
> Antes de escribir, leé para tener el contexto:
> - repo/docs/decisions/001-particionado-y-alta-disponibilidad-del-saldo.md
> - repo/docs/decisions/004-liquidacion-idempotente-y-correcciones.md
> - repo/docs/decisions/007-mensajeria-kafka.md (como ejemplo de formato y tono)
> - repo/ai/notes.md
> 
> Decisión ya tomada (no la cambies): Aurora PostgreSQL, con 4 particiones (clústeres) como describe el ADR-001.
> 
> Requisitos que debe cubrir la base de datos (sección Contexto):
> - Cambiar saldo, movimiento, apuesta y marca de idempotencia en una sola transacción.
> - Escrituras condicionales para que dos apuestas simultáneas no superen el saldo.
> - Copia síncrona y relevo automático.
> - Consultas de auditoría y conciliación para el regulador.
> - Lock no bloqueante (SKIP LOCKED) para el orquestador de liquidación.
> - Probar en local con Docker. Lenguaje Go, nube AWS.
> 
> Opciones a comparar (sección Opciones consideradas), con pros y contras de cada una:
> - RDS PostgreSQL Multi-AZ
> - DynamoDB (es la alternativa más fuerte: tiene transacciones y se particiona sola)
> - MySQL en RDS
> - SQL distribuido (CockroachDB, YugabyteDB, Aurora DSQL)
> - Aurora PostgreSQL
> 
> Motivos de la elección: relevo de unos 30 s frente a 60-120 s de RDS (más margen para el 99.95%); los datos se guardan en 6 copias en 3 zonas, lo que elimina el riesgo de pérdida de datos si cae el respaldo; es compatible con PostgreSQL, así que en local se usa la imagen normal de PostgreSQL.
> 
> Qué sacrificamos: costo estimado entre 20% y 50% mayor que RDS; conviene el modo I/O-Optimized porque el sistema escribe mucho. Marcá los costos como aproximados y a verificar en la calculadora de AWS.
> 
> Qué nos haría cambiar de opinión: que manejar las 4 particiones resulte muy costoso para el equipo de 6 personas (DynamoDB o SQL distribuido pasarían al frente).
> 
> Reglas:
> - Máximo una página (unas 450 palabras).
> - No modifiques ningún otro archivo.
> - No hagas commit.
> - Al terminar, mostrame el texto final y la cantidad de palabras.

## 🤖 Claude · 2026-12-13 22:45

> 🔧 `update_plan` — Voy a leer el contexto y completar el ADR-006.

> 🔧 `Bash` — Show branch and read the context documents

> 🔧 `Write` — C:\Users\Usuario\Claude Code\Traducción ejercicio técnico\repo\docs\decisions\006-base-de-datos-aurora-postgresql.md

> 🔧 `Bash` — Count words and check changed files

> 🔧 `Bash` — Trim text to fit the word limit and show it

> 🔧 `wrap_up` — Completé el ADR-006 (Aurora PostgreSQL) con 448 palabras, sin cambiar los títulos de las secciones. No toqué ningún otro archivo ni hice commit.

Completé el ADR-006 en [006-base-de-datos-aurora-postgresql.md](docs/decisions/006-base-de-datos-aurora-postgresql.md). Tiene **448 palabras**, según `wc -w` y contando títulos y encabezado. No cambié los títulos de las secciones, no toqué ningún otro archivo y no hice commit.

**Texto final:**

---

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
- **Relevo de unos 30 s**, frente a 60-120 s de RDS: más margen para el 99.95% (unos 5 min de caída al mes).
- **Los datos se guardan en 6 copias en 3 zonas**, en el almacenamiento y no en el respaldo: si cae el respaldo no hay riesgo de pérdida de datos.
- **Compatible con PostgreSQL:** en local se usa la imagen normal de PostgreSQL en Docker, con transacciones, escrituras condicionales y `SKIP LOCKED`.

## Qué sacrificamos
- **Costo (aproximado, a verificar en la calculadora de AWS):** entre 20% y 50% más que RDS PostgreSQL.
- Conviene el modo **I/O-Optimized**, porque el sistema escribe mucho: se paga más por instancia, pero no por cada operación de lectura o escritura.
- Seguimos operando 4 particiones a mano (asignación de usuarios, mudanzas, totales de la casa).

## Qué nos haría cambiar de opinión
- Que manejar las 4 particiones resulte muy costoso para el equipo de 6 personas: DynamoDB o SQL distribuido pasarían al frente, porque se particionan solos.

---

- **Recortes:** el primer borrador tenía 471 palabras. Para quedar dentro del límite saqué dos ideas: que el modelo de DynamoDB se diseña según cada consulta y que el SQL distribuido es menos conocido para un equipo de 6. Si te parecen importantes, alguna puede volver a cambio de otra frase.
- **Para revisar:** las desventajas de MySQL y del SQL distribuido las escribí yo, porque no venían en tus indicaciones. La compatibilidad "parcial" con PostgreSQL es una afirmación general, así que conviene confirmarla antes de defenderla en vivo.

