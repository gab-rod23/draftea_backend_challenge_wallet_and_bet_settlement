# Reglas y salvaguardas

Se entrega al agente **junto con cada subtarea**. Si una subtarea contradice estas reglas, mandan las reglas: el agente se detiene y pregunta.

## Contexto que el agente debe leer antes de empezar

- [README](../README.md), [architecture.md](../docs/architecture.md) y los ADR que cite la épica.
- [esquema-de-datos.md](esquema-de-datos.md) y [contrato-de-eventos.md](contrato-de-eventos.md): son contratos; no se cambian sin aprobación.

## Stack

Go (última versión estable), PostgreSQL 16 en Docker como reemplazo local de Aurora, Kafka y Redis en `docker compose`, una carpeta local en lugar de S3. Librerías: `pgx` para PostgreSQL, `go-redis`, un cliente de Kafka elegido en S1.1.3 y `depguard` para las reglas de dependencias. **Cualquier otra dependencia se pide antes de agregarla.**

## Invariantes del dinero (nunca se rompen)

1. **Montos en centavos enteros** (`int64`) junto a su moneda. Nunca `float`. Cuotas con 4 decimales implícitos; el pago se redondea hacia abajo.
2. **Cada transacción contable suma cero.** Los movimientos solo se insertan: nunca `UPDATE` ni `DELETE` sobre `movimientos`.
3. **Una operación de dinero = una transacción en una sola partición.** Nunca se escribe en dos bases en la misma operación.
4. **La clave de idempotencia se guarda en la misma transacción** que el cambio. Repetir un pedido devuelve la respuesta guardada.
5. **El saldo de usuario nunca queda negativo**, salvo por correcciones y contracargos (ADR-003).
6. **Los eventos salen solo por la bandeja de salida**, insertados en la misma transacción que el cambio. Nunca se publica directo a Kafka desde un caso de uso.
7. **Solo el módulo `billetera` escribe** saldos y movimientos.
8. **Ninguna fila compartida se actualiza en cada apuesta** (por ejemplo, el saldo de una cuenta de la casa).

## Definiciones

- **Apuesta abierta:** pendiente de confirmación, en revisión o aceptada. Las tres tienen su monto en "apuestas en juego"; la conciliación las suma a todas.
- **Valores configurables:** lo que todavía es una pregunta a Draftea nunca queda fijo en el código. Hoy: plazo de confirmación (10 s), duración de la espera en vivo (C2), minutos para retirar ganancias (ADR-003) y plazo de correcciones automáticas (24 h hábiles).

## Reglas de trabajo

- **Primero los tests** de las reglas de dinero, como tablas de casos en `dominio/`, sin base de datos.
- Todo lo que toque dinero lleva además un **test de concurrencia** contra PostgreSQL real (N goroutines sobre el mismo usuario) y un **test de repetición** (el mismo pedido dos veces).
- Una subtarea = una rama y un pull request chico. El PR lista los supuestos que hizo el agente.
- Las migraciones siguen **ampliar y después contraer**: solo se agregan; nunca se edita una migración ya aplicada.
- Logs estructurados con `usuario_id`, `apuesta_id` o `mercado_id`; nunca datos personales ni montos en texto libre.

## Salvaguardas: el agente nunca

- Accede a entornos reales ni usa credenciales reales: solo `docker compose` local.
- Desactiva o saltea tests, el linter o las reglas de dependencias (`--no-verify`, `//nolint`, `t.Skip`), ni baja una aserción para que un test pase.
- Cambia el esquema de datos o un evento público sin actualizar el spec y pedir aprobación.
- Resuelve una ambigüedad inventando comportamiento: **se detiene y pregunta**. Ejemplos: un resultado de mercado que la regla de pago no contempla, un caso donde dos invariantes chocan.

## Definición de terminado

- **Subtarea:** `make test` y `make lint` en verde, incluidos los tests de concurrencia y repetición, y su "hecho cuando" cubierto por tests.
- **Historia:** cada criterio de aceptación cubierto por un test con su número en el nombre, y la conciliación ([H1.5](epicas/1-el-dinero-es-correcto.md), completa desde [H3.4](epicas/3-completo.md)) da cero después de los tests de integración.
- **Épica:** su condición de salida, con las épicas anteriores todavía en verde.
- **Revisión humana obligatoria** antes de mezclar cambios en `billetera`, `liquidacion`, `correcciones` o migraciones.
