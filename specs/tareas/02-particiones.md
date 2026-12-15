# T02 · Particiones y tabla de asignación

**Depende de:** T01 · **Módulo:** `internal/particiones` · **Referencias:** [ADR-001](../../docs/decisions/001-particionado-y-alta-disponibilidad-del-saldo.md), [esquema-de-datos.md](../esquema-de-datos.md)

**Objetivo**  
Que cualquier módulo obtenga la conexión de la partición de un usuario sin consultar el catálogo en cada pedido.

**Qué construir**
- Tabla `asignacion` en el catálogo. Al registrar un usuario, se le asigna una partición al azar.
- Copia en memoria de la asignación, refrescada por eventos y por lectura periódica; si el catálogo no responde, se sigue con la copia.
- `ParticionDe(usuario_id)` → conexión. Si el usuario está congelado (`congelado_hasta` futuro), devuelve un error que el llamador traduce a "reintentar".
- Procedimiento `MudarUsuario(usuario, destino)`: congelar, copiar cuentas, movimientos y apuestas abiertas, verificar el saldo al centavo, cambiar la fila, descongelar.

**Criterios de aceptación**
1. Con 10,000 usuarios nuevos, cada partición recibe entre 22% y 28%.
2. Con el catálogo detenido, `ParticionDe` sigue respondiendo para usuarios conocidos.
3. Durante una mudanza, una apuesta del usuario recibe "reintentar"; después de la mudanza se aplica en la partición nueva.
4. Una mudanza interrumpida a mitad de camino deja al usuario en la partición original, sin cambios.

**Fuera de alcance:** agregar particiones nuevas en caliente.

**Prompt**
```text
Lee specs/reglas-y-salvaguardas.md, ADR-001 y specs/tareas/02-particiones.md.
Implementa internal/particiones. La mudanza nunca escribe en dos bases dentro de
una misma transacción: si hace falta hacerlo para que sea atómica, detente y explica
el problema en el PR en lugar de resolverlo.
```
