# ADR-003: Saldo negativo por correcciones

**Estado:** aceptada · **Supuesto relacionado:** C3

**Contexto**  
El proveedor de resultados puede corregir un resultado después de que pagamos a los ganadores. Para entonces, el usuario pudo haber retirado o apostado esa plata. Lo mismo pasa con un contracargo de un depósito. El enunciado exige que el dinero nunca se pierda, cree ni pague dos veces.

**Opciones consideradas**  
1. **Nunca permitir saldo negativo:** descontar solo lo que haya. Pierde plata de la casa sin dejar rastro de la deuda.
2. **Retener todas las ganancias hasta que no haya riesgo de corrección.** Seguro, pero el usuario no puede usar lo que ganó.
3. **Permitir saldo negativo solo por correcciones, más una retención corta para retirar.** Elegida.

**Decisión**  
- La corrección se aplica con **asientos compensatorios**, aunque el saldo quede negativo (deuda). Nunca se edita un movimiento existente.
- Las apuestas hechas con esa plata **se mantienen**.
- Con saldo negativo, el usuario **no puede apostar ni retirar**. La deuda se salda con depósitos futuros.
- Las ganancias se pueden **apostar enseguida**, pero se pueden **retirar recién N minutos** después de acreditadas. Así, las correcciones rápidas encuentran la plata todavía en la plataforma.
- Los contracargos se tratan igual.

**Qué sacrificamos**  
- La casa queda expuesta si el usuario retiró antes de la corrección y no vuelve a depositar.
- Una espera para retirar ganancias.

**Qué nos haría cambiar de opinión**  
- Que el regulador prohíba saldos negativos.
- Que las correcciones tarden en llegar más que N minutos con frecuencia: alargar la retención.
