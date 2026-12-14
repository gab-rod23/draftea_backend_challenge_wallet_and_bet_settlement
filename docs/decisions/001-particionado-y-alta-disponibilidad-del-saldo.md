# ADR-001: Particionado y alta disponibilidad del saldo

**Estado:** aceptada · **Supuesto relacionado:** C1

## Contexto
El enunciado pide 99.95% de disponibilidad para colocar apuestas durante eventos en vivo y, a la vez, que el dinero nunca se pierda ni se pague dos veces. Medido solo en horas con partidos (unas 180 h/mes), el presupuesto de caída es de unos 5 minutos al mes. En el pico conviven unas 12 mil apuestas/s con liquidaciones de unas 8 mil apuestas/s.

## Opciones consideradas
1. **Un solo servidor con respaldo.** Lo más simple y barato, pero cada relevo (30 a 120 s) afecta al 100% de los usuarios, queda al límite en el pico y no tiene forma de crecer.
2. **Proxy que escribe en dos bases y confirma cuando ambas responden.** Cada base decide por su cuenta: con dos apuestas concurrentes que superan el saldo, una base puede aceptar A y la otra B. Además basta que caiga una para que nadie pueda apostar.
3. **Espejo con vuelta al principal original aplicando una cola de cambios.** Obliga a fusionar dos bases que pudieron divergir: decidir qué saldo es el correcto.
4. **N particiones, cada una con principal que decide y respaldo con copia síncrona.** Elegida.

## Decisión
- **4 particiones.** Cada usuario recibe una al azar al registrarse y queda en una **tabla de asignación**, de la que cada instancia guarda una copia en memoria.
- Cada partición es un clúster de **Aurora PostgreSQL** con un **principal** y un **respaldo**: no se confirma al usuario hasta que el dato está guardado en al menos 4 de 6 copias repartidas en 3 zonas. Relevo automático en unos 30 s.
- **Si cae el principal**, el respaldo pasa a ser principal para siempre. El viejo se **concilia** (las diferencias se reportan para revisión humana, nunca se mezclan) y se reconstruye como respaldo.
- **Si cae el respaldo**, el principal sigue solo, con alerta. Con Aurora no hay riesgo de pérdida de datos en ese lapso, porque las copias viven en el almacenamiento y no en el respaldo.
- **Una cuenta de la casa por partición** ("apuestas en juego", "resultado"): cada apuesta se anota completa dentro de un solo servidor. Los totales se suman aparte para reportes.
- Si no se puede confirmar el saldo, la apuesta se rechaza (*fail closed*).
- **Mudar a un usuario** de partición (crecimiento, carga despareja, achicar, exigencias de otro país) es un procedimiento planificado: se lo congela unos segundos, se copian saldo e historial y se cambia su fila.

## Qué sacrificamos
- **Costo:** 8 instancias de base de datos en lugar de 2, y Aurora cuesta más que RDS PostgreSQL.
- Cada relevo deja sin apostar al **25%** de los usuarios durante unos 30 s.
- Los totales de la casa requieren sumar 4 cuentas.
- **Caída de una región entera:** riesgo aceptado. Otra región con copia síncrona agrega latencia, duplica el costo y es difícil de operar para 6 personas.

## Qué nos haría cambiar de opinión
- Una prueba de carga que muestre que un servidor no aguanta su cuarta parte del pico: subir a 8 particiones.
- Que el segundo país exija que los datos residan en su territorio: particiones dedicadas por país.
- Un requisito de disponibilidad ante la caída de una región.
