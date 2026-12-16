# Épica 1 · El dinero es correcto

**Objetivo:** la parte más riesgosa del diseño, probada primero: un saldo que resiste concurrencia, repetidos y caídas.
**Condición de salida:** todas las historias en verde, incluidos los tests de concurrencia y repetición, y la conciliación básica (H1.5) da cero después de los tests de integración.
**Referencias:** [ADR-001](../../docs/decisions/001-particionado-y-alta-disponibilidad-del-saldo.md), [ADR-003](../../docs/decisions/003-saldo-negativo-por-correcciones.md), [ADR-008](../../docs/decisions/008-tres-aplicaciones-desplegables.md), [data-and-events.md §1](../../docs/data-and-events.md), [esquema-de-datos.md](../esquema-de-datos.md)

---

## H1.1 · Base del repositorio

**Al terminar:** tres aplicaciones vacías que arrancan en local, con los módulos separados y las reglas de dependencias verificadas en cada compilación.

**Criterios de aceptación**
1. `make up && make test` funciona en una máquina limpia con Docker.
2. Un import del interior de otro módulo, o de infraestructura desde `dominio/`, hace fallar `make lint`.
3. Las tres apps responden `/salud` y terminan con SIGTERM en menos de 10 s.
4. Un PR de prueba con un error de lint, un test fallando, una dependencia no permitida, un secreto o cobertura menor al 80% queda bloqueado; también uno sin aprobación de otra persona o con un push directo a `main`; uno limpio con aprobación se puede mezclar.

**Subtareas**
- **S1.1.1 Apps y entorno local.** Módulo Go con `cmd/apuestas-billetera`, `cmd/liquidacion` y `cmd/cuotas-eventos`; `docker compose` con 4 PostgreSQL de partición, 1 de catálogo, Kafka y Redis; `make up`, `make test`, `make lint`. *Hecho cuando:* criterios 1 y 3.
- **S1.1.2 Módulos y reglas de dependencias.** `internal/` con los módulos de architecture.md §6, cada uno con `dominio/`, `aplicacion/` y `adaptadores/`; reglas de `depguard`. *Hecho cuando:* criterio 2, con un test que agregue un import prohibido y verifique que el lint falla.
- **S1.1.3 Plataforma.** `internal/plataforma`: conexión a PostgreSQL con reintentos con espera creciente, productor y consumidor de Kafka, logs estructurados, métricas y herramienta de migraciones por base. *Hecho cuando:* una migración de prueba se aplica en las 5 bases. *Aviso:* proponer en el PR el cliente de Kafka y la herramienta de migraciones, con una línea de por qué.
- **S1.1.4 CI y protección de rama.** Los checks de [reglas-y-salvaguardas.md](../reglas-y-salvaguardas.md#controles-automáticos-ci) en GitHub Actions, la protección de la rama principal y el archivo `CODEOWNERS`. Va inmediatamente después de S1.1.1, para que todo PR siguiente pase por los checks. *Hecho cuando:* criterio 4. *Aviso:* la protección de rama la activa una persona con permisos; el agente deja la configuración escrita en el PR.

## H1.2 · Usuario asignado a una partición

**Al terminar:** cualquier módulo obtiene la base de un usuario sin consultar el catálogo en cada pedido.

**Criterios de aceptación**
1. Con 10,000 usuarios nuevos, cada partición recibe entre 22% y 28%.
2. Con el catálogo detenido, la consulta sigue respondiendo para usuarios conocidos.
3. Un usuario con `congelado_hasta` futuro recibe "reintentar".

**Subtareas**
- **S1.2.1 Asignación al azar.** Tabla `asignacion` en el catálogo; al recibir el alta de un usuario (evento del sistema de usuarios, simulado), se le asigna una partición al azar. *Hecho cuando:* criterio 1.
- **S1.2.2 Copia en memoria.** `ParticionDe(usuario_id)` con copia en memoria refrescada por eventos y por lectura periódica. *Hecho cuando:* criterios 2 y 3.

## H1.3 · Registro contable

**Al terminar:** el caso de uso que usan todos los movimientos de dinero, con sus invariantes probadas.

**Criterios de aceptación**
1. Una transacción que no suma cero se rechaza en `dominio`, sin tocar la base.
2. 50 débitos concurrentes de $10 sobre un saldo de $100: exactamente 10 se aplican y el saldo final es 0.
3. El mismo pedido dos veces devuelve la misma respuesta y mueve dinero una sola vez.
4. El usuario de la base de la app no puede hacer `UPDATE` ni `DELETE` sobre `movimientos`.
5. Ninguna operación actualiza filas de cuentas de la casa.

**Subtareas**
- **S1.3.1 Dominio.** `Asiento`, `Transaccion` (valida que sume cero), saldo disponible y saldo retirable, como tablas de casos sin base. *Hecho cuando:* criterio 1.
- **S1.3.2 Tablas y permisos.** `cuentas`, `movimientos`, `claves_idempotencia` en cada partición, con los permisos del criterio 4. *Hecho cuando:* criterio 4.
- **S1.3.3 Caso de uso `Aplicar`.** En una transacción: bloquea la cuenta del usuario (`SELECT … FOR UPDATE`), **después** verifica la clave, valida saldo, inserta asientos, actualiza `saldo` y `version`, guarda clave, respuesta y eventos en la bandeja. *Hecho cuando:* criterios 2, 3 y 5, más el mismo pedido enviado varias veces **a la vez**: todas las copias reciben la misma respuesta, ninguna un error. *Aviso:* escribir primero los tests de concurrencia y repetición contra PostgreSQL real. Verificar la clave antes del bloqueo hace que dos copias simultáneas choquen con la clave única: el dinero queda bien, pero el reintento recibe un error. Implementación de referencia en [src/](../../src/README.md).

## H1.4 · Depósitos, retiros y contracargos

**Al terminar:** el dinero entra y sale de la billetera, con la regla de saldo negativo del ADR-003.

**Criterios de aceptación**
1. El mismo depósito confirmado dos veces, incluso después de borrar su clave de idempotencia, acredita una sola vez.
2. Un retiro mayor al saldo retirable se rechaza aunque el saldo total alcance.
3. Un retiro fallido devuelve el monto reservado.
4. Un contracargo mayor al saldo deja el saldo negativo; con saldo negativo, apostar y retirar se rechazan.
5. Los N minutos de espera para retirar ganancias son configurables (pregunta abierta, ADR-003).

**Subtareas**
- **S1.4.1 Depósito.** Clave `deposito:{id}` e `id_proveedor` único para siempre; adaptador falso del proveedor de pagos. *Hecho cuando:* criterio 1.
- **S1.4.2 Retiro.** Pedido (reserva en `RETIROS_EN_PROCESO`), completado y fallido, con saldo retirable. *Hecho cuando:* criterios 2, 3 y 5.
- **S1.4.3 Contracargo.** Asientos compensatorios que pueden dejar saldo negativo, y bloqueo de apuestas y retiros. *Hecho cuando:* criterio 4.

## H1.5 · Conciliación básica

**Al terminar:** un control que detecta si el dinero deja de cuadrar, corrido al final de cada historia desde ahora.

**Criterios de aceptación**
1. Con datos sanos, da cero.
2. Un asiento suelto o un `saldo` modificado a mano se detecta, y el reporte dice cuál y dónde.

**Subtareas**
- **S1.5.1 Verificaciones 1 y 2.** "Cada transacción suma cero" y "para cada cuenta, la suma de sus movimientos es igual a `saldo`"; `make conciliar`; los tests de integración la llaman al terminar. *Hecho cuando:* criterios 1 y 2. *Aviso:* el job solo lee; nunca corrige diferencias.
