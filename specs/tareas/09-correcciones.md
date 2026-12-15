# T09 · Correcciones de resultados

**Depende de:** T08 · **Módulos:** `internal/correcciones`, `internal/billetera` · **Referencias:** [architecture.md §4](../../docs/architecture.md), [ADR-003](../../docs/decisions/003-saldo-negativo-por-correcciones.md), [ADR-004](../../docs/decisions/004-liquidacion-idempotente-y-correcciones.md)

**Objetivo**  
Aplicar un resultado corregido después de pagar, moviendo solo la diferencia, con trazabilidad completa.

**Qué construir**
- Flujo separado de la liquidación normal, con logs, métricas y alertas propios. Toma los avisos de mercados ya `PAGADO`.
- Calcula con la regla de pago única qué apuestas cambian de resultado; las que no cambian no se tocan.
- Comando por apuesta con clave `correccion:{apuesta}:{versión anterior}:{versión nueva}`. La billetera, en una transacción: mueve la diferencia (puede dejar saldo negativo), cambia el estado directo al nuevo, inserta en `correcciones` y emite `ApuestaReliquidada` y, si corresponde, `SaldoAjustado`.
- Automático hasta 24 h hábiles desde el primer resultado; después, queda pendiente de aprobación manual con alerta.

**Criterios de aceptación**
1. Ganó → perdió: se descuenta lo pagado; si el usuario ya lo gastó, el saldo queda negativo y no puede apostar ni retirar.
2. Perdió → ganó y anulada → ganó: se paga la diferencia exacta.
3. Una corrección nunca deja la apuesta en un estado abierto; la verificación "apuestas en juego" sigue dando cero.
4. Dos correcciones seguidas (V1 → V2 → V3) dejan el saldo como si solo hubiera existido V3.
5. Una corrección pasadas las 24 h hábiles no mueve dinero hasta que alguien la apruebe.

**Fuera de alcance:** el cobro de la deuda (lo resuelve un depósito futuro).

**Prompt**
```text
Lee specs/reglas-y-salvaguardas.md, ADR-003, ADR-004 y esta tarea. No reutilices
el flujo de liquidación normal ni vuelvas la apuesta a ACEPTADA. Agrega un test
de propiedades: para cualquier secuencia de versiones, el saldo final es igual
al de aplicar solo la última.
```
