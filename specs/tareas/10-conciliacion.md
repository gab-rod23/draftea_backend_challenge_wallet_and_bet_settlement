# T10 · Conciliación diaria

**Depende de:** T09 · **Módulo:** `internal/billetera` (job) · **Referencias:** [data-and-events.md §1](../../docs/data-and-events.md)

**Objetivo**  
Demostrar cada día que el dinero cuadra, y despertar a la guardia si no.

**Qué construir**
Job diario por partición que verifica, y alerta ante cualquier diferencia:
1. Cada transacción suma cero.
2. Para cada cuenta de usuario, la suma de sus movimientos es igual a `saldo`.
3. La suma de "apuestas en juego" es igual a la suma de los montos de las apuestas abiertas.
4. Depósitos y retiros coinciden con el reporte del proveedor (archivo simulado).
5. Cada evento archivado tiene su movimiento y viceversa.

Además, `make conciliar` lo corre en local, y los tests de integración lo llaman al terminar.

**Criterios de aceptación**
1. Con datos sanos, las cinco verificaciones dan cero.
2. Insertar a mano un asiento suelto, cambiar un `saldo` o borrar un evento archivado hace fallar la verificación correspondiente, y el reporte dice cuál y dónde.
3. Corre sobre una partición con 10 millones de movimientos en local en menos de 10 minutos, usando la réplica.

**Fuera de alcance:** la conciliación sobre S3 con Athena (en local se usa la carpeta del archivo).

**Prompt**
```text
Lee specs/reglas-y-salvaguardas.md, data-and-events.md §1 y esta tarea. El job
solo lee: nunca corrige diferencias. Escribe un test por cada verificación que
rompa los datos a propósito y compruebe que se detecta.
```
