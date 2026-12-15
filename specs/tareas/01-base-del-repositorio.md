# T01 · Base del repositorio

**Depende de:** nada · **Módulos:** `cmd/`, `internal/plataforma` · **Referencias:** [architecture.md §6](../../docs/architecture.md), [ADR-008](../../docs/decisions/008-tres-aplicaciones-desplegables.md)

**Objetivo**  
Dejar el esqueleto sobre el que trabajan las demás tareas: tres ejecutables, módulos vacíos con sus capas y las reglas de dependencias verificadas en cada compilación.

**Qué construir**
- Módulo Go con `cmd/apuestas-billetera`, `cmd/liquidacion` y `cmd/cuotas-eventos`; cada uno arranca, expone `/salud` y se detiene limpio.
- `internal/` con los módulos de architecture.md §6, cada uno con `dominio/`, `aplicacion/` y `adaptadores/`.
- `docker compose` con 4 PostgreSQL de partición, 1 de catálogo, Kafka y Redis. `make up`, `make test`, `make lint`.
- Migraciones por base (particiones y catálogo) con una herramienta elegida y justificada en el PR.
- `internal/plataforma`: conexión a PostgreSQL con reintentos con espera creciente, productor y consumidor de Kafka, logs estructurados y métricas.
- Reglas de `depguard`: un módulo solo importa la interfaz pública de otro, `dominio` no importa infraestructura.

**Criterios de aceptación**
1. `make up && make test` funciona en una máquina limpia con Docker.
2. Un import de `internal/billetera/adaptadores` desde `internal/apuestas` hace fallar `make lint`.
3. Un import de `pgx` desde cualquier `dominio/` hace fallar `make lint`.
4. Las tres apps responden `/salud` y terminan con SIGTERM en menos de 10 s.

**Fuera de alcance:** lógica de negocio, despliegue en AWS.

**Prompt**
```text
Lee specs/reglas-y-salvaguardas.md y specs/tareas/01-base-del-repositorio.md.
Crea el esqueleto descrito. Propón en el PR el cliente de Kafka y la herramienta
de migraciones, con una línea de por qué cada uno. No escribas lógica de negocio.
Agrega tests que demuestren los criterios 2 y 3 (un import prohibido rompe el lint).
```
