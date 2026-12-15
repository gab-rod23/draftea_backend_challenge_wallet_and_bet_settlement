# ADR-004: Liquidación idempotente y correcciones

**Estado:** aceptada · **Supuesto:** G3

**Contexto**  
El proveedor de resultados entrega al menos una vez, desordena y corrige. Un mercado puede tener 500 mil apuestas: 95% pagado en 60 s, todo en 5 min. El proceso puede caerse a mitad de camino.

**Opciones consideradas**  
1. **Pagar con cada mensaje:** paga dos veces con un duplicado.
2. **"Estado deseado"** (pagar la diferencia con lo ya pagado): correcta, pero difícil de auditar.
3. **Estados, locks con vencimiento e idempotencia.** Elegida.

**Decisión**  
- **Entrada:** descarta duplicados por id de mensaje y versiones viejas; la versión es el timestamp del proveedor. Guarda el resultado y un aviso `ResultadoRecibido` que arranca la liquidación al instante.
- **Ganadoras y anuladas:** varias instancias del orquestador toman lotes con **lock con vencimiento** (60 s) y envían un comando por apuesta. La billetera guarda la clave **apuesta + versión + tipo** en la misma transacción que el pago.
- **Perdedoras:** un comando por partición; tandas de 5,000 con un movimiento agregado. En paralelo con las ganadoras.
- **Recuperación:** un job cada minuto retoma mercados que no avanzan.
- **Correcciones:** flujo separado, con logs y alertas propios. Solo toca las apuestas que cambian de resultado: mueve la diferencia y salta al estado nuevo en una transacción. Automática hasta **24 h hábiles**; después, revisión manual.

**Qué sacrificamos**  
- Más piezas: orquestador, colas, job y flujo de corrección.
- Depender de que el proveedor numere los resultados de forma confiable.

**Qué nos haría cambiar de opinión**  
- Un timestamp no único o no creciente: exigir otra versión o pasar al "estado deseado".
- No llegar al 95% en 60 s en la prueba de carga: más instancias o lotes más grandes.
