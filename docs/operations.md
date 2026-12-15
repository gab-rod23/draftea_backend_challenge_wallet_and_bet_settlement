# Operación

Cifras aproximadas: la carga se confirma con la prueba de carga y los precios con la calculadora de AWS.

## 1. Capacidad

**Volumen promedio.** El enunciado da picos, no promedio. Lo estimamos por tramos semanales con agendas deportivas reales de México: eventos en vivo de 07:00 a medianoche (~16 h/día) y ~3 goles por partido. Los horarios salen de la búsqueda; la carga de cada tramo es supuesto (G11).

| Tramo | h/semana | Apuestas/s |
|---|---|---|
| Liga MX, vie–dom 17:00–23:00 | 18 | 2,000 |
| Champions, mar–mié 11:45–16:00 | 8 | 1,000 |
| Resto con eventos | 86 | 400 |
| Madrugada | 56 | 100 |
| Ráfagas tras goles (~5 min/día) | — | +~10 millones/semana |

Resultado: **~520 apuestas/s** (rango 400–650), ~1,350 millones al mes, **~1.3 TB al mes** a ~1 KB por apuesta con sus movimientos y eventos. El promedio define almacenamiento y costo; los servidores se dimensionan por los picos:

| Carga | Total | Por partición | Quién la absorbe |
|---|---|---|---|
| Apuestas, pico sostenido | 4,000/s | 1,000/s | Escritor de Aurora |
| Ráfaga tras un gol (60 s) | 12,000/s | 3,000/s | Escritor de Aurora |
| Lecturas de saldo (×20) | 240,000/s | — | Redis |
| Liquidación de 500 mil apuestas | ~8,300/s | ~2,100/s | Escritor de Aurora |
| Eventos en el pico | ~44,000/s | ~11,000/s | Publicador y Kafka |

**Escritor de Aurora.** Una apuesta son ~6 escrituras en una transacción. Ráfaga más liquidación: **~5 mil transacciones/s por partición**. **Punto de partida sin verificar:** `db.r7g.2xlarge` (8 vCPU, 64 GB), elegido por referencias generales de PostgreSQL, no por una medición: 4 vCPU quedaría justo y 16 duplicaría el costo sin evidencia. Cambiar de tamaño cuesta un relevo de ~30 s; la prueba de carga fija el tamaño. Ninguna fila compartida se actualiza en cada apuesta (el saldo de la casa se calcula con una suma): una fila así limitaría a cientos de apuestas/s con cualquier servidor. Un usuario muy activo bloquea su saldo ~5 ms por apuesta: hasta ~200 apuestas/s por persona.

**Redis:** 3 fragmentos con réplica (~100 mil lecturas/s cada uno). **Fargate:** con uso objetivo de 30%, la ráfaga de 3 veces entra sin esperar contenedores nuevos (tardan 30–60 s y la ráfaga dura 60). A ~500 apuestas/s por contenedor, el pico pide ~27; en calma, 6 (2 por zona).

**Almacenamiento.** Todo se copia a diario a S3 con Object Lock, inmodificable por 5 años (~80 TB, ~16 TB comprimido). Aurora guarda **12 meses** (~16 TB), dividida por mes: sacar un mes es soltar su división. La operación (correcciones, conciliación, contracargos de hasta 120 días) funcionaría con 3; el año es para el historial que ve el usuario (G13). Lo anterior se consulta en S3 con Athena, en minutos. *Evaluado y postergado:* llevar los meses 4 a 12 a un Aurora Standard aparte ahorraría ~USD 1,200/mes (6%), a cambio de otra base y una mudanza mensual. Conviene si el almacenamiento crece.

### Qué se rompe primero a 10 veces el pico (pregunta 7)

| Orden | Qué | Por qué | Qué hacer |
|---|---|---|---|
| 1 | **Escritor de cada partición** | 30 mil apuestas/s por partición | Ya: la instancia más grande. Después: de 4 a 16 particiones con la tabla de asignación (ADR-001) |
| 2 | Conexiones a la base | ~270 contenedores | RDS Proxy |
| 3 | Límites de la cuenta de AWS | Cuotas de Fargate y red | Pedir aumentos antes de la temporada |
| 4 | Redis y Kafka | 2.4 M lecturas/s, ~440 mil eventos/s | Más fragmentos y servidores, sin cambiar el diseño |

El orquestador escala con instancias, y "una transacción, una partición" sigue valiendo con 16.

## 2. SLOs y cómo se miden

| SLO | Objetivo | Medición |
|---|---|---|
| Disponibilidad de apuestas | 99.95% en horas con eventos (~480 h/mes, **~14 min/mes** de presupuesto) | Respuestas sin error de servidor ÷ total, en el balanceador, en ventanas del calendario de eventos. Un rechazo por regla de negocio es éxito |
| Latencia de apuestas | p99 < 400 ms | En el servidor, desde el balanceador |
| Liquidación | 95% en 60 s; 100% en 5 min | Por mercado, desde que llega el resultado hasta el cierre de cada apuesta |
| Saldo para mostrar | ≤ 1 s de atraso | Edad del dato en Redis |
| Eventos | p99 < 5 s | `publicado_en − creado_en` |
| Depósitos y retiros | 99.9% | Como apuestas, todo el mes |

**Invariante:** la conciliación diaria (data-and-events.md, sección 6) da cero; cualquier diferencia despierta a la guardia.

**Presupuesto:** alertas si el ritmo de errores lo agotaría en una hora (rápida) o en un día (lenta). Agotado, se congelan las funciones nuevas hasta el mes siguiente; arreglos, parches de seguridad y cambios regulatorios siguen, porque frenarlos impediría reducir las caídas futuras.

## 3. Modos de falla

| Falla | Efecto | Respuesta |
|---|---|---|
| Cae el escritor de una partición | ~30 s sin apuestas para el 25% | Relevo automático; la app reintenta con la misma clave. Consume ~7.5 s de los 14 min |
| Cae una zona | Breve | 3 zonas; Aurora y Kafka copian en las 3 |
| Cae la región | Sin servicio | Riesgo aceptado (ADR-001); recuperación manual en otra región: horas |
| Redis no responde | Saldo desde la réplica de la partición | Se limita la tasa de lecturas |
| Cuotas caídas o atrasadas | Sin precio confiable | Se suspenden los mercados afectados |
| Resultados repetidos, desordenados o corregidos | — | Idempotencia y versión (ADR-004) |
| Cae el orquestador o el publicador | Atraso, sin pérdida | Locks con vencimiento (60 s y 10 s) |
| Un comando de dinero falla siempre | Ese pago se atrasa | 5 reintentos con espera creciente (~30 s); después, DLQ y guardia. Nunca se descarta: se reenvía y la idempotencia evita duplicar. Los demás comandos siguen; un débito trabado puede dejar saldo negativo al aplicarse (ADR-003) |
| Despliegue con errores | Errores o latencia en alza | Reversión automática del canario |

## 4. Plan de despliegue

**Cambios de código:** canario en ECS, 5% del tráfico por 10 minutos y después 100%, con reversión automática.
- **Durante partidos moderados** (Liga MX entre semana, Champions): hay errores que solo aparecen con carga. Cada contenedor nuevo recibe la misma carga que uno viejo.
- **Nunca en los eventos más grandes** (Clásicos, finales, Selección), salvo urgencias.
- La alarma de reversión sigue activa **hasta el primer pico**, con la versión anterior lista.
- Los cambios en apuestas, billetera o liquidación pasan antes por una **prueba de carga**. Las migraciones de base siguen "ampliar y después contraer".

**Salida a producción.** Con 3 millones de usuarios, se reemplaza una billetera existente (G12).
- **Desde el principio y durante toda la migración:** sincronización viejo → nuevo de saldos, movimientos y apuestas. Por usuario escribe **un solo sistema**, el que indica la tabla de asignación: nunca dos deciden sobre un saldo (el problema del proxy, ADR-001). Antes de mudar a nadie, la conciliación compara cada saldo en ambos.
1. **Prueba de carga** a 2 veces el pico, con una caída forzada de Aurora.
2. **Empleados** mudados, con dinero real, 2 semanas.
3. **Grupos** del 1%, 10%, 50% y 100%, avanzando si la conciliación da cero y se cumplen los SLOs. Mudar: congelar unos segundos, esperar a la sincronización, verificar el saldo al centavo y cambiar la fila. Volver atrás es lo mismo al revés. Las apuestas abiertas se liquidan donde se hicieron.

Si fuera un sistema nuevo, se limita el producto (acceso anticipado, montos bajos), no a usuarios registrados.

**Guardia:** una persona por semana, con un manual por falla. Solo despiertan las alertas urgentes: dinero en riesgo (conciliación, DLQ) o presupuesto gastándose rápido. Ante algo crítico o complejo, convoca al equipo y puede escalar a sus superiores. Los servicios administrados existen para que la guardia atienda nuestros problemas, no los de la infraestructura.

## 5. Costo mensual estimado

Precios de lista de `us-east-1`; la región de México puede costar algo más.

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

Aurora es más de la mitad: cada partición paga un respaldo síncrono, y el año de historial suma ~USD 2,700. **Cómo bajarlo:** reservar Aurora por 1 año (~USD 1,900/mes) y planes de ahorro de Fargate (~USD 400) apenas la prueba de carga fije los tamaños, lo que deja el total en ~USD 17,500; más adelante, historial en una base más barata y muestreo de trazas.
