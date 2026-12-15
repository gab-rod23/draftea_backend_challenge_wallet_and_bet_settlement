# Contrato de eventos

Formato de los eventos públicos, para quien implemente el publicador o un consumidor. Tópicos, garantías y evolución están en [data-and-events.md](../docs/data-and-events.md).

## Sobre común

Cada evento viaja con un sobre común y su contenido:

```json
{
  "id_evento": "8b1c…",
  "tipo": "ApuestaLiquidada",
  "version_esquema": 1,
  "ocurrido_en": "2026-12-13T21:04:05.120Z",
  "clave": "usuario-123",
  "secuencia": 4182,
  "contenido": {
    "apuesta_id": "a-77…",
    "mercado_id": "m-9…",
    "resultado": "GANADA",
    "monto": 10000,
    "pagado": 20000,
    "moneda": "MXN",
    "version_resultado": 1765659845
  }
}
```

| Campo | Regla |
|---|---|
| `id_evento` | Único. Los consumidores descartan duplicados con él |
| `tipo` | Nombre del evento, en pasado |
| `version_esquema` | Versión registrada en el registro de esquemas |
| `clave` | Define la partición de Kafka y, por lo tanto, el orden |
| `secuencia` | Crece de a uno por clave (la `version` de la cuenta del usuario, o el contador de sus apuestas). Permite detectar huecos y desorden |
| Montos | En centavos, siempre con `moneda` |

## Reglas para implementar

- **Publicador:** un bucle por partición que, ~10 veces por segundo, lee hasta 1,000 filas sin publicar de la bandeja de salida en orden de `id`, las envía, espera la confirmación de Kafka y recién entonces marca `publicado_en`. Un solo publicador activo por partición (lock de 10 s, uno en espera).
- **Perdedoras:** cada tanda de cierre inserta un `ApuestaLiquidada` por apuesta en la misma transacción (`INSERT … SELECT`).
- **Esquemas:** JSON Schema en AWS Glue Schema Registry, con compatibilidad hacia atrás. El despliegue falla si un cambio modifica un campo existente o saca uno no anunciado como obsoleto.

## Criterios de aceptación

- Matar el publicador entre el envío y la marca produce duplicados, nunca huecos en `secuencia`.
- Un consumidor de prueba que lee un tópico completo no ve una `secuencia` menor que la anterior para la misma clave.
- La alarma de demora salta si la fila más vieja sin publicar supera los 5 s.
