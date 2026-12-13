# Supuestos

Cada fila: qué falta o choca en el enunciado, qué asumimos y qué le habríamos preguntado a Draftea. ⚠ = una respuesta distinta cambia la arquitectura. El detalle de cada decisión está en su ADR.

## Contradicciones

| # | Conflicto | Supuesto | Pregunta |
|---|---|---|---|
| C1 ⚠ | 99.95% de disponibilidad contra "el dinero nunca se pierde" | Si no se puede confirmar el saldo, la apuesta se rechaza. La disponibilidad se protege con 4 particiones, cada una con respaldo síncrono: una falla afecta al 25% de los usuarios. [ADR-001](decisions/001-particionado-y-alta-disponibilidad-del-saldo.md) | Ante una falla parcial, ¿rechazar o aceptar con riesgo de sobregiro? |
| C2 ⚠ | Cuotas que cambian varias veces por segundo contra p99 < 400 ms | Si la cuota cambió, la apuesta queda pendiente y el usuario confirma. En vivo hay espera de revisión. El p99 mide el acuse, no la aceptación final. [ADR-002](decisions/002-cambio-de-cuota-y-aceptacion-en-vivo.md) | ¿Duración de la espera de revisión? ¿10 s para confirmar? |
| C3 ⚠ | Corrección después de pagar contra un saldo que nunca es negativo | Se permite saldo negativo solo por correcciones y contracargos; las ganancias se retiran recién N minutos después. [ADR-003](decisions/003-saldo-negativo-por-correcciones.md) | ¿Valor de N? ¿Cómo se cobra la deuda? |
| C4 | Registros inmutables por 5 años contra el derecho de cancelación de datos personales | El registro de movimientos guarda solo identificadores y montos; los datos personales viven en el sistema de usuarios. | ¿El regulador acepta registros seudonimizados? |

## Huecos

| # | Hueco | Supuesto | Pregunta |
|---|---|---|---|
| G1 ⚠ | Tipos de apuesta | Solo apuestas simples ("a una selección"). Combinadas y *cash out* quedan fuera. [ADR-005](decisions/005-alcance-apuestas-simples-y-bonos-fuera.md) | ¿Habrá combinadas en 12 meses? |
| G2 | Resultados no binarios | Cada selección se liquida con un factor: gana, pierde, anulada o fraccional (medio ganada, *dead heat*). | ¿Qué tipos de mercado se ofrecen? |
| G3 ⚠ | Orden y correcciones de resultados | El timestamp del proveedor es la versión. Una corrección revierte y vuelve a pagar, sola hasta 24 h hábiles. Las decisiones oficiales posteriores no cambian apuestas. [ADR-004](decisions/004-liquidacion-idempotente-y-correcciones.md) | ¿El timestamp es único y creciente por mercado? |
| G4 | Inicio del reloj de liquidación | Los 60 s y 5 min cuentan desde que recibimos el resultado. | ¿Confirman? |
| G5 | Lectura de saldo | Para mostrar, hasta 1 s de atraso; para debitar, consistencia fuerte. | ¿Alguien necesita lectura fuerte? |
| G6 | Retiros | Se reserva el monto al pedirlo; si falla, se devuelve. KYC y antifraude son de otro sistema. | ¿Límites? ¿Aprobación manual? |
| G7 ⚠ | Bonos | La billetera solo maneja saldo propio; al equipo de bonos le enviamos eventos. [ADR-005](decisions/005-alcance-apuestas-simples-y-bonos-fuera.md) | ¿Se puede apostar con bono? |
| G8 | País y segunda moneda | Hoy se opera en México, deducido de MXN: el enunciado no lo dice. El segundo país es desconocido y puede exigir otro plazo de retención o que los datos residan en su territorio; la tabla de asignación permite darle particiones propias. Una cuenta por usuario y moneda, en centavos, sin conversión. | ¿Cuál es el segundo país? ¿Exige otro plazo de retención o residencia de datos? ¿Un usuario opera en ambos? |
| G9 | Límites | El monto mínimo y máximo por mercado se valida aquí; los límites de juego responsable llegan de otro sistema como bloqueo. | ¿Qué límites exige el regulador? |
| G10 | Disponibilidad fuera de la colocación | 99.95% para apostar y leer saldo; 99.9% para depósitos y retiros. Un rechazo por regla de negocio cuenta como éxito. | ¿SLO actual de depósitos y retiros? |
