# ADR-002: Cambio de cuota y aceptación de apuestas en vivo

**Estado:** aceptada · **Supuesto relacionado:** C2

## Contexto
Las cuotas cambian varias veces por segundo y el servicio de cuotas es la fuente de verdad. Entre que el usuario ve una cuota y su pedido llega al servidor, la cuota puede cambiar. Además, en vivo alguien puede apostar sabiendo algo que el sistema todavía no refleja (por ejemplo, un gol que ya ocurrió). El enunciado exige p99 < 400 ms al colocar.

## Opciones consideradas
1. **Aceptar en silencio si la cuota mejoró y rechazar si empeoró.** Simple, pero el usuario puede terminar apostando a una cuota que no eligió.
2. **Aceptar al instante, sin espera de revisión.** Cumple el p99 con facilidad, pero queda expuesto a apuestas con información anticipada.
3. **Congelar la cuota ofrecida o tolerar cambios mínimos.** Reducen las confirmaciones, a costa de que la casa asuma la diferencia.
4. **Apuesta pendiente con confirmación del usuario, más espera de revisión en vivo.** Elegida.

## Decisión
- El cliente envía la cuota que vio. Si la vigente es **distinta, mejor o peor**, la apuesta queda `PENDIENTE` a la cuota nueva, con el stake reservado, y se le pide confirmación al usuario.
- Sin respuesta en **10 s (configurable)**, se rechaza y se libera el stake.
- Si la cuota **vuelve a cambiar** mientras el usuario confirma, la apuesta se rechaza y se libera el stake. Así se evitan preguntas en cadena.
- El usuario puede activar **"aceptar cambios de cuota automáticamente"** y no recibe la pregunta. Esto reduce las confirmaciones en la ráfaga posterior a un gol.
- Las apuestas en vivo pasan por una **espera de revisión** antes de quedar aceptadas.
- El **p99 de 400 ms mide el acuse** (`PENDIENTE`, aceptada o rechazada), no la aceptación final.
- Confirmación y vencimiento compiten por la misma apuesta: solo se cambia el estado si todavía está `PENDIENTE`, así que gana el primero.

## Qué sacrificamos
- Un estado y un aviso más en el flujo de la apuesta.
- Usuarios que no activan la aceptación automática verán muchas confirmaciones en vivo, y pueden ver cambiar la cuota otra vez mientras confirman; en ese caso la apuesta se rechaza y tienen que volver a apostar.
- La aceptación final en vivo tarda segundos, no milisegundos.

## Qué nos haría cambiar de opinión
- Que Draftea no use espera de revisión en vivo: la aceptación sería síncrona.
- Datos de uso que muestren muchas apuestas vencidas sin confirmar: ajustar el plazo o activar la aceptación automática por defecto.
