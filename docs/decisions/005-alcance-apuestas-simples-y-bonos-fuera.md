# ADR-005: Alcance: solo apuestas simples y bonos fuera

**Estado:** aceptada · **Supuestos:** G1, G7

**Contexto**  
El enunciado describe apuestas "a una selección" y dice que "cada usuario tiene un saldo". Los bonos aparecen solo como un equipo que recibe nuestros eventos. En México, combinadas y promociones son comunes: su ausencia es un hueco. **Criterio:** se prepara el modelo solo para lo acordado como entrega futura.

**Opciones consideradas**  
- **Combinadas:** (1) solo simples, modelo simple, **elegida**; (2) modelo "apuesta + lista de selecciones", que prepara algo no pedido; (3) construirlas.
- **Bonos:** (1) saldo de bono en nuestra billetera, no pedido; (2) el frontend arma la apuesta mixta, **descartada**: una app alterada crearía dinero y el bono se usaría dos veces; (3) apuesta pendiente hasta que bonos reserva el bono, válida pero dependiente de su sistema; (4) **bonos fuera, solo eventos, elegida**.

**Decisión**  
- Solo apuestas simples, una selección por apuesta.
- Solo saldo propio. Al equipo de bonos, eventos de depósitos, apuestas y liquidaciones.
- Si se confirma que se apuesta con bono, opción 3: la ganancia va al saldo propio y una anulación devuelve cada parte a su saldo.

**Qué sacrificamos**  
- Agregar combinadas obliga a migrar el modelo y la liquidación.
- No se puede apostar con bono.

**Qué nos haría cambiar de opinión**  
- Combinadas en la hoja de ruta, o apuestas con bono.
