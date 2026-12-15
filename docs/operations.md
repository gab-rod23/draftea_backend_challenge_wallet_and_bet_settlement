# Operación

Cifras aproximadas: la prueba de carga confirma la carga y la calculadora de AWS, los precios. Desarrollo completo en [specs/calculos-de-capacidad.md](../specs/calculos-de-capacidad.md).

## 1. Capacidad

**Promedio:** el enunciado da picos, no promedio. Con agendas reales de México (eventos de 07:00 a medianoche, ~3 goles por partido) y una carga supuesta por tramo (G11): **~520 apuestas/s**, ~1,350 millones al mes, **~1.3 TB al mes**. El promedio define almacenamiento y costo; los servidores se dimensionan por los picos:

| Carga | Total | Por partición |
|---|---|---|
| Pico sostenido | 4,000/s | 1,000/s |
| Ráfaga tras un gol (60 s) | 12,000/s | 3,000/s |
| Liquidar 500 mil apuestas | ~8,300/s | ~2,100/s |
| Lecturas de saldo (Redis) | 240,000/s | — |
| Eventos (Kafka) | ~44,000/s | ~11,000/s |

**Escritor de cada partición:** ráfaga más liquidación son ~5 mil transacciones/s. Punto de partida **sin verificar**: 8 vCPU; lo fija la prueba de carga. Ninguna fila compartida se actualiza en cada apuesta. **Redis:** 3 fragmentos. **Fargate:** uso objetivo de 30%, ~27 contenedores en el pico y 6 en calma.

**Almacenamiento:** todo se copia a diario a S3 con Object Lock por 5 años. Aurora guarda **12 meses** (~16 TB) para el historial del usuario (G13); la operación funcionaría con 3. Lo anterior se consulta en S3 con Athena.

### Qué se rompe primero a 10 veces el pico (pregunta 7)

1. **El escritor de cada partición** (30 mil apuestas/s). Ya: la instancia más grande. Después: de 4 a 16 particiones con la tabla de asignación (ADR-001).
2. **Conexiones a la base** (~270 contenedores): RDS Proxy.
3. **Límites de la cuenta de AWS:** pedir aumentos antes de la temporada.
4. **Redis y Kafka:** más fragmentos y servidores, sin cambiar el diseño.

## 2. SLOs y cómo se miden

| SLO | Objetivo | Medición |
|---|---|---|
| Disponibilidad de apuestas | 99.95% en horas con eventos (~14 min/mes) | Respuestas sin error 5xx ÷ total, en el balanceador. Un rechazo de negocio es éxito |
| Latencia de apuestas | p99 < 400 ms | En el balanceador |
| Liquidación | 95% en 60 s; 100% en 5 min | Por mercado, desde que llega el resultado |
| Saldo para mostrar | ≤ 1 s | Edad del dato en Redis |
| Eventos | p99 < 5 s | `publicado_en − creado_en` |
| Depósitos y retiros | 99.9% | Como apuestas, todo el mes |

**Invariante:** la conciliación diaria da cero; una diferencia despierta a la guardia. **Presupuesto:** alertas si se agotaría en una hora o en un día. Agotado, se congelan las funciones nuevas; arreglos, seguridad y cambios regulatorios siguen.

## 3. Modos de falla

| Falla | Respuesta |
|---|---|
| Cae el escritor de una partición | ~30 s sin apuestas para el 25%; relevo automático y reintento con la misma clave |
| Cae una zona / la región | 3 zonas: breve. Región: riesgo aceptado, horas (ADR-001) |
| Redis no responde | Saldo desde la réplica, con límite de tasa |
| Cuotas caídas | Se suspenden los mercados afectados |
| Resultados repetidos o corregidos | Idempotencia y versión (ADR-004) |
| Cae el orquestador o el publicador | Atraso sin pérdida: locks con vencimiento |
| Un pago falla siempre | 5 reintentos con espera creciente; después, DLQ y guardia. Los demás siguen |
| Despliegue con errores | Reversión automática del canario |

## 4. Plan de despliegue

**Cambios:** canario al 5% por 10 minutos, con reversión automática, **durante partidos moderados**: hay errores que solo aparecen con carga. Nunca en los eventos más grandes; la alarma sigue activa hasta el primer pico. Los cambios en el camino del dinero pasan antes por una prueba de carga.

**Salida a producción:** con 3 millones de usuarios, se reemplaza una billetera existente (G12). Desde el principio, sincronización viejo → nuevo, con **un solo sistema que escribe por usuario** (el de la tabla de asignación). Después: prueba de carga a 2 veces el pico con una caída forzada, empleados 2 semanas, y grupos del 1%, 10%, 50% y 100% si la conciliación da cero. Mudar a un usuario: congelar unos segundos, verificar el saldo al centavo y cambiar su fila.

**Guardia:** una persona por semana, con manual por falla; solo despiertan las alertas de dinero en riesgo o de presupuesto. Ante algo crítico convoca al equipo y puede escalar.

## 5. Costo mensual estimado

**~USD 20,000** (rango 15–28 mil), con precios de lista de `us-east-1`: Aurora ~10,600 (instancias y 12 meses de datos), Kafka ~2,500, Fargate ~2,000, observabilidad ~2,000, red ~1,500, Redis ~1,000 y S3 ~500. **Para bajarlo:** reservar Aurora y planes de ahorro de Fargate apenas la prueba de carga fije los tamaños (~USD 17,500); más adelante, historial en una base más barata.
