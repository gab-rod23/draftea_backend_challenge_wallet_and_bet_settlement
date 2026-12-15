# Épica 4 · Listo para producción

**Objetivo:** reemplazar los números supuestos por mediciones, detectar problemas antes que los usuarios y traer a los usuarios de la billetera actual.
**Condición de salida:** las épicas 1 a 3 siguen en verde, los criterios de [calculos-de-capacidad.md](../calculos-de-capacidad.md) se cumplen en un entorno del tamaño de producción y la conciliación da cero en todos los escenarios de falla.
**Referencias:** [operations.md](../../docs/operations.md), [calculos-de-capacidad.md](../calculos-de-capacidad.md), [ADR-001](../../docs/decisions/001-particionado-y-alta-disponibilidad-del-saldo.md)

---

## H4.1 · Prueba de carga

**Al terminar:** sabemos cuánto aguanta el sistema y qué se rompe primero.

**Criterios de aceptación**
1. Los de [calculos-de-capacidad.md](../calculos-de-capacidad.md): 2 veces el pico con p99 < 400 ms, y liquidar 500 mil apuestas durante la ráfaga con el 95% en 60 s.
2. El reporte indica qué se rompe primero y con cuánta carga, para contrastar con la pregunta 7 de operations.md.

**Subtareas**
- **S4.1.1 Generador de carga.** Perfiles: pico sostenido, ráfaga tras un gol (3 veces por 60 s) y liquidación durante la ráfaga. *Hecho cuando:* reproduce cada perfil en local a escala reducida.
- **S4.1.2 Corrida y reporte.** En el entorno del tamaño de producción: p50/p99, tiempos de liquidación, demora de eventos y CPU de cada base. *Hecho cuando:* criterios 1 y 2. *Aviso:* no ajustar el sistema para pasar la prueba; si un número no se cumple, reportarlo con la medición y una hipótesis.

## H4.2 · Pruebas de fallas

**Al terminar:** cada falla de operations.md §3 se probó a propósito, con carga.

**Criterios de aceptación**
1. Matar el escritor de una partición, el orquestador o el publicador; cortar Redis; pausar Kafka: nada se pierde ni se paga dos veces y la conciliación da cero.
2. Para cada falla, el reporte mide el tiempo sin servicio y el atraso.

**Subtareas**
- **S4.2.1 Escenarios.** Un script por falla, corrido durante la prueba de carga. *Hecho cuando:* criterios 1 y 2.

## H4.3 · Alertas de SLO

**Al terminar:** la guardia se entera antes que los usuarios.

**Criterios de aceptación**
1. Cada SLO de operations.md §2 tiene su métrica y un tablero.
2. Alertas por consumo del presupuesto de caídas: rápida (se agotaría en una hora) y lenta (en un día).
3. Solo despiertan a la guardia el dinero en riesgo (conciliación, cola de fallidos) y el consumo rápido.

**Subtareas**
- **S4.3.1 Métricas y tableros.** *Hecho cuando:* criterio 1.
- **S4.3.2 Alertas.** *Hecho cuando:* criterios 2 y 3, probadas con fallas inyectadas en H4.2.

## H4.4 · Mudanza de usuarios entre particiones

**Al terminar:** un usuario se puede mover de partición sin perder ni duplicar dinero.

**Criterios de aceptación**
1. Durante la mudanza, una apuesta del usuario recibe "reintentar"; después, se aplica en la partición nueva.
2. Una mudanza interrumpida deja al usuario en la partición original, sin cambios.
3. El saldo verificado al centavo antes de cambiar la asignación.

**Subtareas**
- **S4.4.1 Procedimiento.** Congelar, copiar cuentas, movimientos y apuestas abiertas, verificar, cambiar la fila, descongelar. *Hecho cuando:* criterios 1 a 3. *Aviso:* nunca escribir en dos bases dentro de una misma transacción; si hace falta para que sea atómica, detenerse y explicar el problema.

## H4.5 · Migración desde la billetera actual

**Al terminar:** los usuarios de la billetera existente pasan al sistema nuevo por grupos (G12).

**Criterios de aceptación**
1. Por cada usuario escribe un solo sistema: el que indica la tabla de asignación.
2. Antes de mudar un grupo, la conciliación entre ambos sistemas da cero para cada saldo.
3. Volver atrás un grupo es el mismo procedimiento al revés.
4. Las apuestas abiertas se liquidan en el sistema donde se hicieron.

**Subtareas**
- **S4.5.1 Diseño de la sincronización.** *Bloqueada hasta que Draftea responda G12* (tecnología actual y si se pueden leer sus cambios). *Hecho cuando:* un documento aprobado elige cómo leer el sistema viejo.
- **S4.5.2 Sincronización viejo → nuevo.** Saldos, movimientos y apuestas. *Hecho cuando:* criterio 1, y el nuevo refleja los cambios del viejo en segundos.
- **S4.5.3 Mudanza por grupos.** Empleados, 1%, 10%, 50% y 100%, avanzando solo si la conciliación da cero y se cumplen los SLOs. *Hecho cuando:* criterios 2 a 4.
