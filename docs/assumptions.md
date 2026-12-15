# Supuestos

Hueco → **supuesto** → *pregunta a Draftea*. ⚠ = cambiaría la arquitectura; van primero.

**Contradicciones**  

- **C1 ⚠ 99.95% contra "el dinero nunca se pierde".** → **Sin saldo confirmado, se rechaza; 4 particiones: una falla afecta al 25%** ([ADR-001](decisions/001-particionado-y-alta-disponibilidad-del-saldo.md)). → *¿Rechazar o aceptar con riesgo de sobregiro?*
- **C2 ⚠ Cuotas que cambian varias veces por segundo contra p99 < 400 ms.** → **Si la cuota cambió, el usuario confirma; en vivo hay espera de revisión; el p99 mide el acuse** ([ADR-002](decisions/002-cambio-de-cuota-y-aceptacion-en-vivo.md)). → *¿Cuánto dura la espera?*
- **C3 ⚠ Corregir después de pagar contra un saldo nunca negativo.** → **Negativo solo por correcciones y contracargos; las ganancias se retiran N minutos después** ([ADR-003](decisions/003-saldo-negativo-por-correcciones.md)). → *¿N? ¿Cómo se cobra la deuda?*
- **C4 Inmutable 5 años contra el derecho de cancelación.** → **Movimientos sin datos personales.** → *¿Aceptan registros seudonimizados?*

**Huecos**  

- **G1 ⚠ Tipos de apuesta.** → **Solo simples** ([ADR-005](decisions/005-alcance-apuestas-simples-y-bonos-fuera.md)). → *¿Combinadas en 12 meses?*
- **G3 ⚠ Orden y correcciones de resultados.** → **El timestamp del proveedor es la versión; corrección automática hasta 24 h hábiles** ([ADR-004](decisions/004-liquidacion-idempotente-y-correcciones.md)). → *¿Es único y creciente?*
- **G7 ⚠ Bonos.** → **Solo saldo propio; bonos recibe eventos** (ADR-005). → *¿Se apuesta con bono?*
- **G11 Volumen y horas en vivo.** → **Por agendas reales: ~16 h/día en vivo (~14 min/mes de caída), ~520 apuestas/s** ([operations](operations.md)). → *¿Volumen real por hora? ¿Los 12 mil/s incluyen goles simultáneos?*
- **G12 Sistema actual.** → **3 millones de usuarios implican reemplazar una billetera: sincronizar y mudar por grupos.** → *¿Tecnología actual? ¿Apuestas abiertas al mudar?*
- **G2 Resultados no binarios.** → **Factor por selección: gana, pierde, anulada o fraccional.** → *¿Qué mercados?*
- **G4 Reloj de liquidación.** → **Desde que recibimos el resultado.** → *¿Confirman?*
- **G5 Lectura de saldo.** → **Mostrar con hasta 1 s de atraso; debitar con consistencia fuerte.**
- **G6 Retiros y límites.** → **El retiro reserva el monto; KYC, antifraude y juego responsable son de otro sistema; aquí, mínimos y máximos por mercado.** → *¿Aprobación manual?*
- **G8 País y moneda.** → **México (por MXN); una cuenta por moneda.** → *¿Segundo país? ¿Residencia de datos?*
- **G10 Otras operaciones.** → **99.9% para depósitos y retiros.** → *¿SLO actual?*
- **G13 Historial.** → **El último año en la base; lo anterior, en el archivo.** → *¿Cuánto muestra la app?*
