# Draftea: billetera y liquidación de apuestas

Diseño de la billetera y la liquidación de apuestas de una casa de apuestas en México: 3 millones de usuarios, picos de 12 mil apuestas/s y dinero que nunca se pierde ni se paga dos veces. Es un diseño, sin código: la capacidad de la base queda por verificar con una prueba de carga. Mapa: [supuestos](docs/assumptions.md) · [arquitectura](docs/architecture.md) · [datos y eventos](docs/data-and-events.md) · [operación](docs/operations.md) · [ADRs](docs/decisions/README.md) · [specs](specs/README.md) · [uso de IA](ai/notes.md).

**Enfoque**  
El dinero manda sobre la disponibilidad: ante la duda, se rechaza. Cada usuario vive en una partición, así que cada operación de dinero es una transacción local. Lo que se repite (reintentos, duplicados, caídas a mitad de camino) se vuelve inofensivo con claves de idempotencia guardadas junto al movimiento. Pocas piezas, para un equipo de 6.

**Las 5 decisiones que más importan**  
1. **4 particiones de Aurora PostgreSQL por usuario**, con copia síncrona y relevo en ~30 s: una falla afecta al 25% ([ADR-001](docs/decisions/001-particionado-y-alta-disponibilidad-del-saldo.md), [006](docs/decisions/006-base-de-datos-aurora-postgresql.md)).
2. **Registro de partida doble como fuente de verdad**, con el saldo de la casa calculado para no crear una fila por la que todas las apuestas hagan fila ([datos](docs/data-and-events.md)).
3. **Liquidación idempotente:** un comando por ganadora, perdedoras cerradas por tandas con una suma, locks con vencimiento y correcciones en un flujo aparte ([ADR-004](docs/decisions/004-liquidacion-idempotente-y-correcciones.md)).
4. **Cambio de cuota con confirmación y espera en vivo;** el p99 de 400 ms mide el acuse ([ADR-002](docs/decisions/002-cambio-de-cuota-y-aceptacion-en-vivo.md)).
5. **Bandeja de salida y Kafka:** eventos al menos una vez, en orden por usuario, con esquemas que solo se amplían ([ADR-007](docs/decisions/007-mensajeria-kafka.md)).

**Los 3 riesgos principales**  
1. **Capacidad de la base sin medir:** 8 vCPU es un punto de partida; si no alcanza, 8 o 16 particiones.
2. **Versiones del proveedor de resultados:** todo depende de un timestamp único y creciente por mercado (G3); si no lo garantiza, exigir otra versión o liquidar por "estado deseado".
3. **Migración desde la billetera actual:** que dos sistemas decidan sobre un mismo saldo (G12); un solo sistema escribe por usuario y cada grupo se muda si la conciliación da cero.

**Qué dejamos fuera y por qué:** combinadas, *cash out* y bonos (no se piden: [ADR-005](docs/decisions/005-alcance-apuestas-simples-y-bonos-fuera.md)); KYC, antifraude y juego responsable (otros sistemas); conversión de monedas; resistencia a la caída de una región (duplica el costo para un riesgo aceptado).

**Qué haría después:** prueba de carga a 2 veces el pico y un test que intente romper la concurrencia del saldo; llevar a Draftea las preguntas ⚠; estudiar la billetera actual para diseñar la sincronización.

**Preguntas:** 1–4 en [arquitectura §3–5](docs/architecture.md#3-secuencia-colocación-de-una-apuesta), 5–6 en [datos §1–2](docs/data-and-events.md), 7 en [operación §1](docs/operations.md), 8 en arquitectura §6, 9 arriba.
