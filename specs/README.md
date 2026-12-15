# Especificaciones para agentes de IA

Lo que le daríamos a un agente de IA (o a otro ingeniero) para construir el sistema: épicas, historias y subtareas con criterios de aceptación, más las reglas y salvaguardas que valen para todas.

## Cómo está organizado

- **Épica = hito.** Una etapa con condición de salida: no se empieza la siguiente sin la anterior en verde.
- **Historia:** algo que funciona y se prueba desde afuera. Lleva los criterios de aceptación.
- **Subtarea:** un PR y un prompt para el agente. Tiene su "hecho cuando" y, si hace falta, un aviso particular.

| Épica | Historias | Qué demuestra al terminar |
|---|---|---|
| [1 · El dinero es correcto](epicas/1-el-dinero-es-correcto.md) | H1.1–H1.5 | Saldo correcto bajo concurrencia y repetidos; depósitos y retiros; conciliación básica |
| [2 · Apostar y cobrar](epicas/2-apostar-y-cobrar.md) | H2.1–H2.8 | El MVP de punta a punta: apostar, recibir el resultado, pagar ganadoras y cerrar perdedoras |
| [3 · Completo](epicas/3-completo.md) | H3.1–H3.4 | Correcciones, saldo en Redis, archivo, limpieza y conciliación completa |
| [4 · Listo para producción](epicas/4-listo-para-produccion.md) | H4.1–H4.5 | Números medidos, fallas probadas, alertas, mudanzas y migración |

```mermaid
flowchart LR
    E1["1 · El dinero es correcto"] --> E2["2 · Apostar y cobrar"] --> E3["3 · Completo"] --> E4["4 · Listo para producción"]
```

Dentro de una épica, las historias van en orden. Las que no comparten módulos pueden ir en paralelo con dos agentes: H2.1–H2.4 (apuestas) con H2.5 (eventos), y H3.2 (Redis) con H3.3 (archivo).

## Cómo se usa

1. Darle al agente [reglas-y-salvaguardas.md](reglas-y-salvaguardas.md) y el prompt de abajo, con **una sola subtarea**.
2. El agente trabaja en una rama y abre un PR chico con los supuestos que hizo.
3. Una persona revisa el PR; es obligatorio en billetera, liquidación, correcciones y migraciones.
4. Cuando todas las subtareas de una historia están mezcladas, se corren sus criterios de aceptación y la conciliación.

**Prompt para cada subtarea** (reemplazar lo que está entre `< >`):

```text
Lee specs/reglas-y-salvaguardas.md y, en specs/epicas/<archivo de la épica>, la
historia <H> completa, incluidos sus criterios de aceptación.
Implementa solo la subtarea <S>. Escribe primero los tests de su "hecho cuando",
después el código. Respeta el aviso de la subtarea si lo tiene.
Abre un PR con lo que hiciste y los supuestos que tomaste. Si algo no está claro
o choca con las reglas, detente y pregunta en lugar de decidir.
```

## Fuera de alcance

Infraestructura en AWS (ECS, Aurora, MSK, despliegue canario): se arma con el equipo de plataforma a partir de [operations.md](../docs/operations.md). También quedan fuera el sistema de usuarios, KYC, el proveedor de pagos real y el frontend: se simulan con adaptadores falsos.

## Referencias compartidas

- [esquema-de-datos.md](esquema-de-datos.md): tablas, estados de la apuesta y claves de idempotencia.
- [contrato-de-eventos.md](contrato-de-eventos.md): sobre común y reglas del publicador.
- [calculos-de-capacidad.md](calculos-de-capacidad.md): cifras de carga y costo, y criterios de la prueba de carga.
