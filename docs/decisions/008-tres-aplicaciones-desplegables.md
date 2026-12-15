# ADR-008: Tres aplicaciones desplegables

**Estado:** aceptada · **Relacionada con:** [architecture.md](../architecture.md), secciones 2 y 6

## Contexto
El sistema tiene ocho responsabilidades: apuestas, billetera, resultados, liquidación, correcciones, cuotas, eventos y particiones. Lo construyen y operan 6 personas, guardia incluida. Cada pieza desplegable suma tableros, alertas, despliegues y manuales. Al mismo tiempo, cada apuesta debe responder en p99 < 400 ms, y la liquidación trabaja a ráfagas cuando terminan los partidos.

## Opciones consideradas
1. **Un monolito.** Lo más simple de operar, pero una ráfaga de liquidación le quita recursos a las apuestas, y cualquier despliegue toca el camino del dinero.
2. **Un microservicio por responsabilidad.** Respeta la responsabilidad única también al desplegar, pero son ocho piezas que operar para 6 personas, y la apuesta pasaría por un salto de red interno entre apuestas y billetera.
3. **Pocas aplicaciones que agrupan módulos de comportamiento parecido.** Elegida.

## Decisión
- **Arrancamos con 3 aplicaciones** para tener menos piezas que mantener:
  - **App 1, apuestas y billetera:** el camino de cada apuesta, sin saltos de red internos. Es la única que mueve dinero.
  - **App 2, resultados, liquidación y correcciones:** trabaja a ráfagas y no debe quitarle recursos a las apuestas.
  - **App 3, cuotas y eventos:** solo mueve mensajes; no toca dinero.
- **La responsabilidad única se respeta en el código:** cada responsabilidad es un módulo propio, y unas reglas de dependencias impiden que un módulo use el interior de otro. Agrupar es una decisión de despliegue, no de diseño.

## Qué sacrificamos
- Dentro de una app, la falla o el despliegue de un módulo puede afectar a sus vecinos.
- Los módulos de una misma app escalan juntos, aunque uno necesite más que otro.

## Qué nos haría cambiar de opinión
Separar un módulo en su propia aplicación es mover su arranque a otro `cmd/`, sin rediseñar. Lo haríamos si:
- las métricas o la prueba de carga muestran que un módulo necesita escalar distinto que sus vecinos;
- la falla de un módulo afecta a otro de la misma app;
- el equipo crece y dos grupos se pisan al desplegar.

Separar no agrega capacidad por sí solo: si la prueba de carga da mal porque no alcanza la base de datos, la respuesta es agrandarla o sumar particiones (ADR-001).
