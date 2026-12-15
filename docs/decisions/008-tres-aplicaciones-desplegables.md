# ADR-008: Tres aplicaciones desplegables

**Estado:** aceptada · **Relacionada con:** [architecture.md](../architecture.md), secciones 2 y 6

**Contexto**  
Ocho responsabilidades (apuestas, billetera, resultados, liquidación, correcciones, cuotas, eventos y particiones) para 6 personas, guardia incluida. Cada pieza desplegable suma tableros, alertas y manuales. Las apuestas piden p99 < 400 ms y la liquidación trabaja a ráfagas.

**Opciones consideradas**  
1. **Un monolito:** una ráfaga de liquidación le quita recursos a las apuestas.
2. **Un microservicio por responsabilidad:** ocho piezas para 6 personas y un salto de red en cada apuesta.
3. **Pocas aplicaciones que agrupan módulos parecidos.** Elegida.

**Decisión**  
- **3 aplicaciones** para empezar con menos piezas:
  - **App 1, apuestas y billetera:** el camino de cada apuesta; la única que mueve dinero.
  - **App 2, resultados, liquidación y correcciones:** trabaja a ráfagas.
  - **App 3, cuotas y eventos:** solo mueve mensajes.
- **La responsabilidad única vive en el código:** un módulo por responsabilidad, con reglas de dependencias. Agrupar es una decisión de despliegue.

**Qué sacrificamos**  
- Un módulo con fallas puede afectar a sus vecinos de app, y escalan juntos.

**Qué nos haría cambiar de opinión**  
Separar un módulo es mover su arranque a otro `cmd/`. Lo haríamos si las métricas o la prueba de carga muestran que necesita escalar distinto, si su falla afecta a otro, o si el equipo crece. Separar no agrega capacidad si el límite es la base: ahí se agranda o se suman particiones (ADR-001).
