# T06 · Entrada de resultados

**Depende de:** T05 · **Módulo:** `internal/resultados` · **Referencias:** [architecture.md §4](../../docs/architecture.md), [ADR-004](../../docs/decisions/004-liquidacion-idempotente-y-correcciones.md)

**Objetivo**  
Recibir resultados del proveedor y dejar solo los nuevos, en orden, listos para liquidar.

**Qué construir**
- Webhook del proveedor (y consumidor equivalente). Cada mensaje trae id, mercado, resultado y timestamp (la versión).
- En una transacción del catálogo: descartar ids ya vistos (`resultados_recibidos`, 30 días), descartar versiones menores o iguales a la vigente, guardar el resultado vigente, pasar el mercado a `PAGO_EN_PROCESO` y dejar `ResultadoRecibido` en la bandeja.
- Si el mercado ya está `PAGADO`, el aviso es de corrección (lo toma T09).
- Regla de dominio "qué le corresponde a una apuesta con este resultado": factor gana, pierde, anulada o fraccional; pago redondeado hacia abajo. **Una sola implementación**, usada por T07, T08 y T09.

**Criterios de aceptación**
1. El mismo mensaje dos veces: un solo `ResultadoRecibido`.
2. Versión 2 y después versión 1: la 1 se descarta.
3. Tabla de casos de la regla de pago: gana, pierde, anulada, medio ganada, *dead heat* con 2 y 3 empatados, cuotas con redondeo.
4. Un tipo de resultado desconocido se rechaza con alerta; nunca se interpreta.

**Fuera de alcance:** la firma o autenticación del proveedor (se asume resuelta en el balanceador).

**Prompt**
```text
Lee specs/reglas-y-salvaguardas.md, ADR-004 y esta tarea. La regla de pago va en
dominio, sin base de datos, con una tabla de casos. Si un tipo de mercado no queda
claro con G2 de assumptions.md, detente y pregunta.
```
