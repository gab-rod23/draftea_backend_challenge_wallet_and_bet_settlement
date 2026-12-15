# T11 · Prueba de carga y fallas

**Depende de:** T10 · **Ubicación:** `pruebas/carga` · **Referencias:** [operations.md](../../docs/operations.md), [calculos-de-capacidad.md](../calculos-de-capacidad.md)

**Objetivo**  
Reemplazar los números supuestos (tamaño de la base, instancias, tiempos de liquidación) por mediciones.

**Qué construir**
- Generador de carga con perfiles: pico sostenido, ráfaga tras un gol (3 veces por 60 s) y liquidación de un mercado de 500 mil apuestas durante la ráfaga.
- Escenarios de falla: matar el escritor de una partición, el orquestador, el publicador; cortar Redis; pausar Kafka.
- Reporte con p50/p99 de colocación, tiempo hasta el 95% y el 100% de liquidación, demora de eventos y uso de CPU de cada base.
- Al terminar cada escenario, la conciliación (T10).

**Criterios de aceptación**
Los de [calculos-de-capacidad.md](../calculos-de-capacidad.md), corridos en un entorno de prueba del tamaño de producción (no en local), más:
1. En todos los escenarios de falla, la conciliación da cero: nada se pierde ni se paga dos veces.
2. El reporte indica qué se rompe primero y con cuánta carga, para contrastar con la pregunta 7 de operations.md.

**Fuera de alcance:** caída de una región.

**Prompt**
```text
Lee specs/reglas-y-salvaguardas.md, operations.md, calculos-de-capacidad.md y esta
tarea. Construye el generador y los escenarios; no ajustes el sistema para pasar
la prueba. Si un número no se cumple, repórtalo con la medición y una hipótesis.
```
