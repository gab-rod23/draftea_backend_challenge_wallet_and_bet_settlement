# Especificaciones para agentes de IA

Lo que le daríamos a un agente de IA (o a otro ingeniero) para construir el sistema: tareas en orden, criterios de aceptación, reglas y salvaguardas.

## Cómo se usan

1. Darle al agente [reglas-y-salvaguardas.md](reglas-y-salvaguardas.md) y **una sola tarea** por vez, con su prompt.
2. El agente trabaja en una rama y abre un PR chico con los supuestos que hizo.
3. Una persona revisa el PR. Es obligatorio en billetera, liquidación, correcciones y migraciones.
4. Recién con el PR mezclado y la definición de terminado cumplida, se pasa a la tarea siguiente.

## Tareas

| # | Tarea | Depende de | Qué queda andando |
|---|---|---|---|
| [T01](tareas/01-base-del-repositorio.md) | Base del repositorio | — | Tres apps vacías, entorno local y reglas de dependencias |
| [T02](tareas/02-particiones.md) | Particiones | T01 | Asignación de usuarios y mudanzas |
| [T03](tareas/03-billetera.md) | Billetera | T02 | Partida doble, idempotencia, depósitos y retiros |
| [T04](tareas/04-colocacion-de-apuestas.md) | Cuotas y colocación | T03 | Apostar, confirmar cambios de cuota y revisión en vivo |
| [T05](tareas/05-eventos.md) | Eventos | T03 | Publicador, saldo en Redis y archivo |
| [T06](tareas/06-entrada-de-resultados.md) | Entrada de resultados | T05 | Resultados sin duplicados y regla de pago |
| [T07](tareas/07-liquidacion.md) | Liquidación | T04, T06 | Pago de ganadoras y anuladas, recuperación |
| [T08](tareas/08-cierre-de-perdedoras.md) | Perdedoras | T07 | Cierre por tandas |
| [T09](tareas/09-correcciones.md) | Correcciones | T08 | Resultados corregidos después de pagar |
| [T10](tareas/10-conciliacion.md) | Conciliación | T09 | Prueba diaria de que el dinero cuadra |
| [T11](tareas/11-prueba-de-carga-y-fallas.md) | Carga y fallas | T10 | Números medidos en lugar de supuestos |

```mermaid
flowchart LR
    T01 --> T02 --> T03
    T03 --> T04
    T03 --> T05 --> T06
    T04 --> T07
    T06 --> T07 --> T08 --> T09 --> T10 --> T11
```

T04 y T05 pueden avanzar en paralelo, con dos agentes, porque no tocan los mismos módulos.

## Referencias compartidas

- [esquema-de-datos.md](esquema-de-datos.md): tablas, estados de la apuesta y claves de idempotencia.
- [contrato-de-eventos.md](contrato-de-eventos.md): sobre común y reglas del publicador.
- [calculos-de-capacidad.md](calculos-de-capacidad.md): cifras de carga y costo, y criterios de la prueba de carga.
