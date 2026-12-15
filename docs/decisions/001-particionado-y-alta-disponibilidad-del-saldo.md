# ADR-001: Particionado y alta disponibilidad del saldo

**Estado:** aceptada · **Supuesto:** C1

**Contexto**  
Se pide 99.95% para apostar en vivo (~14 min/mes de caída, G11) y que el dinero nunca se pierda ni se pague dos veces. En el pico conviven ~12 mil apuestas/s con liquidaciones de ~8 mil/s: la **capacidad** descarta un solo servidor.

**Opciones consideradas**  
1. **Un servidor con respaldo:** simple, pero al límite en el pico y sin forma de crecer.
2. **Proxy que escribe en dos bases:** cada una decide sola; con dos apuestas que juntas superan el saldo, una puede aceptar A y la otra B.
3. **Espejo que vuelve al principal original:** obliga a fusionar bases que divergieron.
4. **N particiones con principal y respaldo síncrono.** Elegida.

**Decisión**  
- **4 particiones.** Cada usuario recibe una al azar y queda en una **tabla de asignación**, copiada en memoria en cada instancia.
- Cada partición es un clúster **Aurora PostgreSQL**: se confirma cuando el dato está en 4 de 6 copias en 3 zonas; relevo automático en ~30 s. El viejo principal se concilia (diferencias a revisión humana, nunca se mezclan).
- **Cuentas de la casa en cada partición:** cada apuesta se anota en un solo servidor; su saldo se calcula sumando movimientos.
- Si no se puede confirmar el saldo, se rechaza (*fail closed*).
- **Mudar a un usuario** es planificado: congelarlo unos segundos, copiar y cambiar su fila.

**Qué sacrificamos**  
- **Costo:** 8 instancias en lugar de 2.
- Cada relevo deja sin apostar al **25%** durante ~30 s.
- **Caída de una región:** riesgo aceptado; otra región síncrona suma latencia y duplica el costo.

**Qué nos haría cambiar de opinión**  
- Una prueba de carga en la que un servidor no aguante su cuarta parte del pico: 8 particiones.
- Que el segundo país exija residencia de datos: particiones propias.
- Un requisito ante la caída de una región.
