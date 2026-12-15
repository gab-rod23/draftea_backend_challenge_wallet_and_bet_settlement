# Cálculos de capacidad y costo (detalle)

Desarrollo de las cifras resumidas en [operations.md](../docs/operations.md). Sirven de entrada para la prueba de carga: cada número marcado como supuesto se reemplaza por una medición.

## Volumen promedio por tramos

El enunciado da picos, no promedio. Tramos semanales con agendas deportivas reales de México: eventos en vivo de 07:00 a medianoche (~16 h/día) y ~3 goles por partido. Los horarios salen de la búsqueda; la carga de cada tramo es supuesto (G11).

| Tramo | h/semana | Apuestas/s |
|---|---|---|
| Liga MX, vie–dom 17:00–23:00 | 18 | 2,000 |
| Champions, mar–mié 11:45–16:00 | 8 | 1,000 |
| Resto con eventos | 86 | 400 |
| Madrugada | 56 | 100 |
| Ráfagas tras goles (~5 min/día) | — | +~10 millones/semana |

Resultado: ~520 apuestas/s (rango 400–650), ~1,350 millones al mes, ~1.3 TB al mes a ~1 KB por apuesta con sus movimientos y eventos.

## Escritor de Aurora

- Una apuesta son ~6 escrituras en una transacción (apuesta, dos asientos, saldo, clave, evento).
- Ráfaga (3,000/s) más liquidación (~2,100/s) por partición: ~5 mil transacciones/s.
- `db.r7g.2xlarge` (8 vCPU, 64 GB) es un punto de partida por referencias generales de PostgreSQL, no una medición: 4 vCPU quedaría justo y 16 duplicaría el costo sin evidencia. Cambiar de tamaño cuesta un relevo de ~30 s.
- Un usuario muy activo bloquea su saldo ~5 ms por apuesta: hasta ~200 apuestas/s por persona.

## Redis y Fargate

- Redis: 240 mil lecturas/s en 3 fragmentos con réplica (~100 mil/s cada uno).
- Fargate: ~500 apuestas/s por contenedor; con uso objetivo de 30%, el pico pide ~27 contenedores y la calma 6 (2 por zona). La ráfaga dura 60 s y un contenedor nuevo tarda 30–60 s: por eso el margen ya debe estar.

## Almacenamiento

- S3 con Object Lock, 5 años: ~80 TB, ~16 TB comprimido.
- Aurora, 12 meses: ~16 TB, dividida por mes; sacar un mes es soltar su división.
- Evaluado y postergado: meses 4 a 12 en un Aurora Standard aparte ahorrarían ~USD 1,200/mes (6%), a cambio de otra base y una mudanza mensual.

## Costo (precios de lista de `us-east-1`)

| Componente | Detalle | USD/mes |
|---|---|---|
| Aurora, 4 particiones | 8 × `db.r7g.2xlarge` I/O-Optimized | ~6,300 |
| Almacenamiento Aurora | ~16 TB (12 meses) y respaldos | ~3,800 |
| Kafka (MSK) | 3 servidores, 7 días de retención | ~2,500 |
| Fargate | ~40 vCPU de promedio, picos de ~120 | ~2,000 |
| Observabilidad | Métricas, logs y trazas | ~2,000 |
| Red | Balanceador, NAT, tráfico entre zonas | ~1,500 |
| Redis | 6 × `cache.r7g.large` | ~1,000 |
| Aurora, catálogo | 2 × `db.r7g.large` | ~500 |
| S3 | ~16 TB con Object Lock | ~500 |
| **Total** | | **~20,000 (rango 15–28 mil)** |

Ahorros: Aurora reservada por 1 año (~USD 1,900/mes) y planes de ahorro de Fargate (~USD 400) llevan el total a ~USD 17,500.

## Criterios de aceptación de la prueba de carga

- 2 veces el pico (8,000 apuestas/s sostenidas y ráfagas de 24,000/s) con p99 < 400 ms.
- Liquidar un mercado de 500 mil apuestas durante la ráfaga: 95% en 60 s.
- Una caída forzada del escritor de una partición no pierde ni duplica dinero, y la conciliación da cero.
