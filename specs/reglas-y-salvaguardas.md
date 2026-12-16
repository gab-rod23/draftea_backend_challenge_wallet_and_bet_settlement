# Reglas y salvaguardas

Se entrega al agente **junto con cada subtarea**. Si una subtarea contradice estas reglas, mandan las reglas: el agente se detiene y pregunta.

## Contexto que el agente debe leer antes de empezar

- [README](../README.md), [architecture.md](../docs/architecture.md) y los ADR que cite la épica.
- [esquema-de-datos.md](esquema-de-datos.md) y [contrato-de-eventos.md](contrato-de-eventos.md): son contratos; no se cambian sin aprobación.

## Stack

Go (última versión estable), PostgreSQL 16 en Docker como reemplazo local de Aurora, Kafka y Redis en `docker compose`, una carpeta local en lugar de S3. Librerías: `pgx` para PostgreSQL, `go-redis`, un cliente de Kafka elegido en S1.1.3 y `depguard` para las reglas de dependencias. **Cualquier otra dependencia se pide antes de agregarla.**

**Idioma:** el código va en inglés: paquetes, tipos, funciones, tablas, columnas, valores, eventos, comentarios y mensajes de los tests. Los documentos y los PR, en español. Los nombres de tablas y valores de estos specs se traducen con la [tabla de equivalencias](esquema-de-datos.md#nombres-en-el-código).

## Invariantes del dinero (nunca se rompen)

1. **Montos en centavos enteros** (`int64`) junto a su moneda. Nunca `float`. Cuotas con 4 decimales implícitos; el pago se redondea hacia abajo.
2. **Cada transacción contable suma cero.** Los movimientos solo se insertan: nunca `UPDATE` ni `DELETE` sobre `movimientos`.
3. **Una operación de dinero = una transacción en una sola partición.** Nunca se escribe en dos bases en la misma operación.
4. **La clave de idempotencia se guarda en la misma transacción** que el cambio. Repetir un pedido devuelve la respuesta guardada. La clave se verifica **después** de bloquear la cuenta del usuario: así dos copias que llegan a la vez no chocan (lo encontró la prueba de [src/](../src/README.md)).
5. **El saldo de usuario nunca queda negativo**, salvo por correcciones, contracargos y comandos aplicados desde la cola de fallidos (ADR-003, operations.md §3).
6. **Los eventos salen solo por la bandeja de salida**, insertados en la misma transacción que el cambio. Nunca se publica directo a Kafka desde un caso de uso.
7. **Solo el módulo `billetera` escribe** saldos y movimientos.
8. **Ninguna fila compartida se actualiza en cada apuesta** (por ejemplo, el saldo de una cuenta de la casa).

## Definiciones

- **Apuesta abierta:** pendiente de confirmación, en revisión o aceptada. Las tres tienen su monto en "apuestas en juego"; la conciliación las suma a todas.
- **Valores configurables:** lo que todavía es una pregunta a Draftea nunca queda fijo en el código. Hoy: plazo de confirmación (10 s), duración de la espera en vivo (C2), minutos para retirar ganancias (ADR-003) y plazo de correcciones automáticas (24 h hábiles).

## Reglas de trabajo

- **Primero los tests** de las reglas de dinero, como tablas de casos en `domain/`, sin base de datos.
- Todo lo que toque dinero lleva además un **test de concurrencia** contra PostgreSQL real (N goroutines sobre el mismo usuario) y un **test de repetición** (el mismo pedido dos veces).
- Los tests de concurrencia corren con `-race` y sin esperas fijas (`time.Sleep`): se sincronizan con canales o barreras. Un test que "a veces pasa" no prueba nada.
- Toda llamada a otro sistema (base, Kafka, Redis, proveedor) tiene un tiempo máximo (`context` con timeout). Una llamada sin límite puede frenar un proceso entero.
- Una subtarea = una rama y un pull request chico. El PR lista los supuestos que hizo el agente.
- **Solo se toca lo de la subtarea.** Si el agente encuentra un error en algo ya terminado, lo anota en el PR; no lo arregla ahí.
- Las migraciones siguen **ampliar y después contraer**: solo se agregan; nunca se edita una migración ya aplicada.
- Logs estructurados con `usuario_id`, `apuesta_id` o `mercado_id`; nunca datos personales ni montos en texto libre.

## Salvaguardas: el agente nunca

- Accede a entornos reales ni usa credenciales reales: solo `docker compose` local.
- Desactiva o saltea tests, el linter o las reglas de dependencias (`--no-verify`, `//nolint`, `t.Skip`), ni baja una aserción para que un test pase.
- Mezcla su propio PR, ni aprueba uno.
- Cambia el esquema de datos o un evento público sin actualizar el spec y pedir aprobación.
- Edita un criterio de aceptación o un "hecho cuando" para que coincida con su código: si no se cumple, lo reporta.
- Resuelve una ambigüedad inventando comportamiento: **se detiene y pregunta**. Ejemplos: un resultado de mercado que la regla de pago no contempla, un caso donde dos invariantes chocan.

## Controles automáticos (CI)

Corren en cada PR. Si uno falla, GitHub no deja mezclar.

| Check | Qué verifica | Herramienta |
|---|---|---|
| Calidad de código | Formato, errores comunes y reglas de dependencias entre módulos | `golangci-lint` (incluye `gofmt`, `go vet`, `depguard`) |
| Dependencias | Vulnerabilidades conocidas; ninguna librería fuera de la lista permitida | `govulncheck` + comparación de `go.mod` con la lista |
| Secretos | Ninguna contraseña ni clave en el código | `gitleaks` |
| Tests unitarios | Reglas del dinero en `domain/`, sin base | `go test -race` |
| Tests de integración | Concurrencia, repetición y conciliación en cero al final, contra PostgreSQL, Kafka y Redis reales | `go test -race` con `docker compose` |
| Cobertura | Al menos **80%** de líneas cubiertas, sumando unitarios e integración (sin contar `cmd/` ni código generado) | `go test -coverprofile` |
| Contratos | Eventos que solo amplían; migraciones que se aplican sobre una base vacía | Control de esquemas (S2.5.2) + migraciones desde cero |

**Protección de la rama principal (`main`)**, sin excepciones, ni siquiera para administradores:
- Nadie hace push directo: todo cambio entra por un PR desde otra rama.
- Para mezclar hacen falta todos los checks en verde y aprobaciones de **miembros del equipo distintos del autor**: una en general, dos en `billetera`, `liquidacion`, `correcciones` y migraciones. Los responsables de cada módulo se definen en `CODEOWNERS`.
- Un commit nuevo en el PR anula las aprobaciones anteriores.
- La rama tiene que estar al día con `main` antes de mezclar.
- No se permite reescribir la historia (`push --force`) ni borrar `main`.

La cobertura es un piso, no la meta: lo que hay que probar lo dicen los criterios de aceptación. Un test que pasa por el código sin verificar el resultado no cuenta como cubierto en la revisión. La prueba de carga no corre en cada PR: corre a mano antes de cada versión que toque el camino del dinero (H4.1). El despliegue (CD) queda fuera de alcance, con la infraestructura de AWS.

## Definición de terminado

- **Subtarea:** todos los checks de CI en verde y su "hecho cuando" cubierto por tests.
- **Historia:** cada criterio de aceptación cubierto por un test con su número en el nombre, y la conciliación ([H1.5](epicas/1-el-dinero-es-correcto.md), completa desde [H3.4](epicas/3-completo.md)) da cero después de los tests de integración.
- **Épica:** su condición de salida, con las épicas anteriores todavía en verde.
- **Revisión humana obligatoria** antes de mezclar cambios en `billetera`, `liquidacion`, `correcciones` o migraciones.
