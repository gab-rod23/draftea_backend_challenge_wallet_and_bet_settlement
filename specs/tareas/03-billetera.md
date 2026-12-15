# T03 · Billetera

**Depende de:** T02 · **Módulo:** `internal/billetera` · **Referencias:** [data-and-events.md §1](../../docs/data-and-events.md), [ADR-003](../../docs/decisions/003-saldo-negativo-por-correcciones.md), [esquema-de-datos.md](../esquema-de-datos.md)

**Objetivo**  
El único módulo que mueve dinero: registro de partida doble, saldo, idempotencia, depósitos y retiros.

**Qué construir**
- Tablas `cuentas`, `movimientos`, `claves_idempotencia`, `totales_casa` en cada partición. El usuario de la base de la app no tiene permiso de `UPDATE` ni `DELETE` sobre `movimientos`.
- `dominio`: `Asiento`, `Transaccion` (valida que sume cero), saldo disponible y saldo retirable (saldo menos pagos con `retirable_desde` futuro).
- Caso de uso genérico `Aplicar(clave, transaccion, cambios, eventos)`: en una transacción, verifica la clave, bloquea la cuenta del usuario (`SELECT … FOR UPDATE`), valida saldo, inserta asientos, actualiza `saldo` y `version`, guarda clave, respuesta y eventos en la bandeja.
- Depósito confirmado (clave `deposito:{id}` y `id_proveedor` único), pedido de retiro (reserva en `RETIROS_EN_PROCESO`), retiro completado o fallido, contracargo (puede dejar saldo negativo).
- Job que calcula el saldo de las cuentas de la casa y lo guarda en `totales_casa`.

**Criterios de aceptación**
1. Una transacción que no suma cero es rechazada en `dominio`, sin tocar la base.
2. 50 débitos concurrentes de $10 sobre un saldo de $100: exactamente 10 se aplican y el saldo final es 0.
3. El mismo depósito confirmado dos veces, incluso después de borrar su clave de idempotencia, acredita una sola vez.
4. Un retiro mayor al saldo retirable se rechaza aunque el saldo total alcance.
5. Un contracargo mayor al saldo deja el saldo negativo; con saldo negativo, apostar y retirar se rechazan.
6. Ninguna operación actualiza filas de cuentas de la casa.

**Fuera de alcance:** la integración con el proveedor de pagos (se simula con un adaptador falso).

**Prompt**
```text
Lee specs/reglas-y-salvaguardas.md, data-and-events.md §1, ADR-003 y esta tarea.
Escribe primero los tests de dominio como tablas de casos y los tests de
concurrencia y repetición contra PostgreSQL; después la implementación. Cada
criterio de aceptación debe tener un test con su número en el nombre.
```
