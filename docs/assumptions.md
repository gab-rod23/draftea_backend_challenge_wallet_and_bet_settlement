# Supuestos

Qué falta o choca en el enunciado, qué asumimos y qué le preguntaríamos a Draftea. ⚠ = una respuesta distinta cambia la arquitectura. El detalle está en cada ADR.

## Contradicciones

| # | Conflicto | Supuesto | Pregunta |
|---|---|---|---|
| C1 ⚠ | 99.95% contra "el dinero nunca se pierde" | Si no se puede confirmar el saldo, la apuesta se rechaza. 4 particiones con respaldo síncrono: una falla afecta al 25%. [ADR-001](decisions/001-particionado-y-alta-disponibilidad-del-saldo.md) | Ante una falla parcial, ¿rechazar o aceptar con riesgo de sobregiro? |
| C2 ⚠ | Cuotas que cambian varias veces por segundo contra p99 < 400 ms | Si la cuota cambió, el usuario confirma; en vivo hay espera de revisión. El p99 mide el acuse. [ADR-002](decisions/002-cambio-de-cuota-y-aceptacion-en-vivo.md) | ¿Duración de la espera? ¿10 s para confirmar? |
| C3 ⚠ | Corregir después de pagar contra un saldo nunca negativo | Saldo negativo solo por correcciones y contracargos; las ganancias se retiran N minutos después. [ADR-003](decisions/003-saldo-negativo-por-correcciones.md) | ¿Valor de N? ¿Cómo se cobra la deuda? |
| C4 | Registros inmutables 5 años contra el derecho de cancelación | Los movimientos guardan solo identificadores y montos; los datos personales viven en otro sistema. | ¿Aceptan registros seudonimizados? |

## Huecos

| # | Hueco | Supuesto | Pregunta |
|---|---|---|---|
| G1 ⚠ | Tipos de apuesta | Solo simples; combinadas y *cash out* fuera. [ADR-005](decisions/005-alcance-apuestas-simples-y-bonos-fuera.md) | ¿Combinadas en 12 meses? |
| G2 | Resultados no binarios | Factor por selección: gana, pierde, anulada o fraccional (*dead heat*). | ¿Qué mercados se ofrecen? |
| G3 ⚠ | Orden y correcciones | El timestamp del proveedor es la versión; corrección automática hasta 24 h hábiles. [ADR-004](decisions/004-liquidacion-idempotente-y-correcciones.md) | ¿Timestamp único y creciente por mercado? |
| G4 | Reloj de liquidación | Cuenta desde que recibimos el resultado. | ¿Confirman? |
| G5 | Lectura de saldo | Mostrar: hasta 1 s de atraso; debitar: consistencia fuerte. | ¿Alguien necesita lectura fuerte? |
| G6 | Retiros | El monto se reserva al pedirlo. KYC y antifraude son de otro sistema. | ¿Límites? ¿Aprobación manual? |
| G7 ⚠ | Bonos | Solo saldo propio; al equipo de bonos le enviamos eventos. [ADR-005](decisions/005-alcance-apuestas-simples-y-bonos-fuera.md) | ¿Se apuesta con bono? |
| G8 | País y segunda moneda | México, deducido de MXN. Una cuenta por moneda, sin conversión; el segundo país puede tener particiones propias. | ¿Qué país? ¿Otra retención o residencia de datos? ¿Un usuario en ambos? |
| G9 | Límites | Mínimos y máximos por mercado aquí; juego responsable llega de otro sistema. | ¿Qué exige el regulador? |
| G10 | Disponibilidad fuera de apuestas | 99.95% apostar y leer saldo; 99.9% depósitos y retiros. | ¿SLO actual? |
| G11 | Volumen y horas en vivo | Por agendas reales de México: ~16 h/día en vivo (~14 min/mes de caída permitida), ~5 min de ráfagas por día, ~520 apuestas/s. [operations.md](operations.md) | ¿Volumen real por hora? ¿Los 12 mil/s incluyen goles simultáneos? |
| G12 | Sistema actual | Con 3 millones de usuarios, se reemplaza una billetera: sincronización desde el principio y mudanza por grupos. | ¿Tecnología actual? ¿Qué pasa con apuestas abiertas al mudar? |
| G13 | Historial visible | El último año en la base; lo anterior, solo en el archivo. | ¿Cuánto historial muestra la app? |
