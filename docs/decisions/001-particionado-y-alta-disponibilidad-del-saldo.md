# ADR-001: Particionado y alta disponibilidad del saldo

**Estado:** aceptada · **Supuesto relacionado:** C1

## Contexto
El enunciado pide 99.95% para apostar durante eventos en vivo y que el dinero nunca se pierda ni se pague dos veces. En horas con eventos (~480 h/mes, G11), el presupuesto de caída es de ~14 minutos al mes. En el pico conviven ~12 mil apuestas/s con liquidaciones de ~8 mil/s: es la **capacidad**, más que la disponibilidad, lo que descarta un solo servidor.

## Opciones consideradas
1. **Un solo servidor con respaldo.** Simple y barato, pero al límite en el pico y sin forma de crecer; cada relevo afecta al 100%.
2. **Proxy que escribe en dos bases.** Cada base decide por su cuenta: con dos apuestas que juntas superan el saldo, una puede aceptar A y la otra B. Y si cae una, nadie apuesta.
3. **Espejo que vuelve al principal original con una cola de cambios.** Obliga a fusionar bases que pudieron divergir.
4. **N particiones, cada una con principal que decide y respaldo con copia síncrona.** Elegida.

## Decisión
- **4 particiones.** Cada usuario recibe una al azar al registrarse y queda en una **tabla de asignación**, de la que cada instancia guarda una copia en memoria.
- Cada partición es un clúster de **Aurora PostgreSQL** con un **principal** y un **respaldo**: no se confirma al usuario hasta que el dato está guardado en al menos 4 de 6 copias repartidas en 3 zonas. Relevo automático en unos 30 s.
- **Si cae el principal**, el respaldo pasa a ser principal para siempre. El viejo se **concilia** (las diferencias se reportan para revisión humana, nunca se mezclan) y se reconstruye como respaldo.
- **Si cae el respaldo**, el principal sigue solo, con alerta. Con Aurora no hay riesgo de pérdida de datos en ese lapso, porque las copias viven en el almacenamiento y no en el respaldo.
- **Cuentas de la casa en cada partición:** cada apuesta se anota completa en un solo servidor. Su saldo se calcula sumando movimientos, no se actualiza en cada apuesta (sería una fila por la que todas harían fila).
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
