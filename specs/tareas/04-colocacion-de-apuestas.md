# T04 · Cuotas y colocación de apuestas

**Depende de:** T03 · **Módulos:** `internal/cuotas`, `internal/apuestas` · **Referencias:** [architecture.md §3](../../docs/architecture.md), [ADR-002](../../docs/decisions/002-cambio-de-cuota-y-aceptacion-en-vivo.md)

**Objetivo**  
Colocar una apuesta en p99 < 400 ms sin llamadas de red a otros servicios, con confirmación ante cambios de cuota y espera de revisión en vivo.

**Qué construir**
- `cuotas`: adaptador del proveedor que publica en Kafka y copia en memoria de cuotas y mercados en cada instancia de App 1.
- `POST /apuestas` con mercado, selección, cuota vista, monto y código de la app. Clave `apuesta:{usuario}:{código}`.
- Estados de la apuesta según [esquema-de-datos.md](../esquema-de-datos.md): pendiente de confirmación (10 s), en revisión (en vivo), aceptada, rechazada.
- `POST /apuestas/{id}/confirmar`; vencimiento de pendientes y fin de la espera de revisión por un proceso que toma apuestas con `vence_en` pasado (`SKIP LOCKED`).
- Preferencia del usuario "aceptar cambios automáticamente".

**Criterios de aceptación**
1. Dos apuestas simultáneas que juntas superan el saldo: una aceptada, la otra rechazada por saldo.
2. El mismo pedido repetido (timeout del cliente) devuelve la misma apuesta; nunca se crean dos.
3. Dos usuarios con el mismo código de la app crean apuestas distintas.
4. Cuota distinta (mejor o peor) y sin aceptación automática: apuesta pendiente con el monto reservado.
5. Confirmación y vencimiento simultáneos: gana el primero; el monto nunca se libera y se apuesta a la vez.
6. Mercado suspendido durante la espera en vivo: rechazada y monto devuelto.
7. Con 4,000 apuestas/s en local repartidas en 4 particiones, el p99 medido en el servidor es menor a 400 ms (o el PR explica por qué la máquina local no alcanza).

**Fuera de alcance:** límites de juego responsable (llegan como bloqueo de otro sistema; se simula).

**Prompt**
```text
Lee specs/reglas-y-salvaguardas.md, architecture.md §3, ADR-002 y esta tarea.
El camino de la apuesta no puede hacer llamadas de red fuera de su partición.
Todo cambio de saldo pasa por el caso de uso Aplicar de internal/billetera.
```
