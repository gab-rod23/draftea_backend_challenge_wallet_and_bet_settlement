# Prueba de código: saldo bajo concurrencia e idempotencia

La porción más fina que prueba la parte más riesgosa del diseño: **mover dinero de un usuario sin perderlo, crearlo ni aplicarlo dos veces**, aunque los pedidos lleguen a la vez, repetidos o se corte la conexión a mitad de camino. Es el caso de uso `Apply` de la historia H1.3 ([specs](../specs/epicas/1-el-dinero-es-correcto.md)), con depósitos y apuestas sobre una partición de PostgreSQL.

El código está en inglés y los documentos en español; la equivalencia de nombres está en [esquema-de-datos.md](../specs/esquema-de-datos.md#nombres-en-el-código).

## Qué riesgo elimina

| Riesgo | Prueba | Resultado |
|---|---|---|
| Dos apuestas a la vez que juntas superan el saldo (pregunta 1) | 50 débitos de $10 al mismo tiempo sobre $100 | Exactamente 10 aceptados, saldo final 0 |
| Timeout del cliente y reintento (pregunta 2) | El mismo pedido dos veces, en serie | Una sola aplicación, misma respuesta |
| Reintento mientras el original sigue en curso | 20 copias del mismo pedido a la vez, 30 rondas | **Encontró un error del diseño** (abajo); corregido |
| Caída a mitad de camino | Se corta la conexión justo antes del `COMMIT` | No queda nada; el reintento se aplica una vez |
| Todo junto | 600 envíos al azar: 4 usuarios, depósitos y apuestas, cada pedido 3 veces a la vez | Saldos exactos, nunca negativos |
| Que el saldo deje de cuadrar sin que nadie se entere | Conciliación al final de **cada** prueba; además, datos alterados a mano a propósito | Cero diferencias; lo alterado se detecta y se informa |
| Que alguien edite el historial | `UPDATE` y `DELETE` sobre `entries` (movimientos) con el rol de la app | Permiso denegado |

## Lo que encontró

El spec decía: verificar la clave de idempotencia y después bloquear la cuenta del usuario. Con dos copias del mismo pedido a la vez, las dos veían "la clave no existe" y avanzaban. La segunda esperaba el bloqueo, y al guardar la clave chocaba con la restricción única.

- **El dinero quedaba bien:** la restricción única deshacía la segunda transacción entera. La conciliación daba cero.
- **El reintento recibía un error** en lugar de la respuesta guardada: 46 de 600 envíos en la prueba mezclada. Un cliente así cree que su apuesta falló cuando se aceptó.

**Corrección:** bloquear la cuenta **primero** y verificar la clave **después**. Todos los pedidos con la misma clave son del mismo usuario y bloquean la misma fila, así que la segunda copia espera y encuentra la respuesta de la primera. Se actualizaron la subtarea S1.3.3 y la regla 4 de [reglas-y-salvaguardas.md](../specs/reglas-y-salvaguardas.md).

## Lo que no prueba

- **Capacidad:** una computadora local no se parece a Aurora. Los números siguen dependiendo de la prueba de carga (H4.1).
- **Relevo de Aurora** y el resto del sistema: liquidación, eventos publicados en Kafka, correcciones.

## Cómo correrlo

Solo hace falta Docker. Go corre dentro de un contenedor.

```powershell
docker compose run --rm tests
```

Corre todas las pruebas con el detector de carreras (`-race`) y muestra la cobertura: 84% en total, 100% en `domain/`. Para apagar la base al terminar: `docker compose down -v`.

En GitHub, el [CI](../.github/workflows/ci.yml) corre lo mismo en cada PR que cambia `src/`, junto con el linter, la lista de dependencias permitidas, la búsqueda de vulnerabilidades y la de secretos.

## Organización

- `migrations/001_wallet.sql`: tablas de [esquema-de-datos.md](../specs/esquema-de-datos.md) y el rol de la app, que solo puede insertar movimientos.
- `internal/wallet/domain/`: la regla "cada transacción suma cero", sin base de datos.
- `internal/wallet/wallet.go`: `Apply`. Bloquea la cuenta, verifica la clave, valida el saldo y guarda en una sola transacción los movimientos, el saldo nuevo, el evento en la bandeja de salida y la clave con su respuesta.
- `internal/wallet/reconciliation.go`: verificaciones de H1.5. Solo lee; nunca corrige.
- `allowed-dependencies.txt` y `.golangci.yml`: dependencias permitidas y la regla que impide que `domain/` use la base.
