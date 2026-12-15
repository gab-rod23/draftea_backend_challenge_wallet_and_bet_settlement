# ADR-002: Cambio de cuota y aceptación de apuestas en vivo

**Estado:** aceptada · **Supuesto:** C2

**Contexto**  
Las cuotas cambian varias veces por segundo: entre que el usuario ve una y su pedido llega, puede cambiar. En vivo, alguien puede apostar sabiendo algo que el sistema aún no refleja (un gol que ya ocurrió). Se exige p99 < 400 ms al colocar.

**Opciones consideradas**  
1. **Aceptar en silencio si la cuota mejoró:** el usuario apuesta a una cuota que no eligió.
2. **Aceptar al instante, sin espera:** expuesto a apuestas con información anticipada.
3. **Congelar la cuota o tolerar cambios mínimos:** la casa asume la diferencia.
4. **Apuesta pendiente con confirmación, más espera de revisión en vivo.** Elegida.

**Decisión**  
- Si la cuota vigente es **distinta, mejor o peor**, la apuesta queda `PENDIENTE` a la cuota nueva, con el monto reservado, y el usuario confirma.
- Sin respuesta en **10 s**, o si la cuota vuelve a cambiar, se rechaza y se libera el monto.
- El usuario puede activar **"aceptar cambios automáticamente"**.
- En vivo, una **espera de revisión** antes de aceptar.
- El **p99 mide el acuse** (pendiente, aceptada o rechazada), no la aceptación final.
- Confirmación y vencimiento compiten: solo cambia el estado si sigue `PENDIENTE`.

**Qué sacrificamos**  
- Un estado y un aviso más.
- Muchas confirmaciones en vivo para quien no active la aceptación automática.
- En vivo, la aceptación final tarda segundos.

**Qué nos haría cambiar de opinión**  
- Que Draftea no use espera en vivo: aceptación síncrona.
- Muchas apuestas vencidas sin confirmar: ajustar el plazo o activar la aceptación automática por defecto.
