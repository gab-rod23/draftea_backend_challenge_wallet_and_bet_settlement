# T08 · Cierre de perdedoras por tandas

**Depende de:** T07 · **Módulo:** `internal/billetera` · **Referencias:** [data-and-events.md §4](../../docs/data-and-events.md), [ADR-004](../../docs/decisions/004-liquidacion-idempotente-y-correcciones.md)

**Objetivo**  
Cerrar cientos de miles de apuestas perdedoras con pocas transacciones, en paralelo con las ganadoras.

**Qué construir**
- Comando por partición "cerrar perdedoras del mercado M, versión V", enviado por el orquestador junto con los de ganadoras.
- En la billetera, tandas de 5,000 en una transacción cada una: `UPDATE … SET estado = 'PERDIDA' … RETURNING monto` sobre apuestas abiertas que no ganaron y no están anuladas; un asiento agregado con la suma, de "apuestas en juego" a "resultado de la casa" (referencia `mercado:versión:tanda`); `INSERT … SELECT` de un `ApuestaLiquidada` por apuesta.
- Repetir hasta que la tanda venga vacía.

**Criterios de aceptación**
1. 200 mil perdedoras se cierran en ⌈200,000 / 5,000⌉ = 40 transacciones.
2. El comando repetido o interrumpido a mitad de camino no cierra ninguna apuesta dos veces y la suma total movida es exacta.
3. Una ganadora con el pago todavía en cola nunca se cierra como perdedora.
4. Cada perdedora tiene su evento, con `secuencia` creciente por usuario.

**Fuera de alcance:** cambiar el tamaño de tanda en caliente.

**Prompt**
```text
Lee specs/reglas-y-salvaguardas.md, data-and-events.md §4 y esta tarea. Las
perdedoras se cierran con consultas sobre el conjunto, nunca apuesta por apuesta
desde Go. El filtro es "no ganó y no está anulada", no "no está pagada".
```
