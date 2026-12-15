# T05 · Publicador de eventos, saldo para mostrar y archivo

**Depende de:** T03 · **Módulo:** `internal/eventos` · **Referencias:** [data-and-events.md §2](../../docs/data-and-events.md), [contrato-de-eventos.md](../contrato-de-eventos.md)

**Objetivo**  
Llevar los eventos de las bandejas de salida a Kafka en orden y sin perderlos, mantener el saldo en Redis y archivar en S3.

**Qué construir**
- Publicador por partición según el contrato: lee en orden de `id`, envía, espera confirmación, marca `publicado_en`. Un solo activo por partición (lock de 10 s, uno en espera).
- Registro de esquemas JSON en el repositorio y una verificación en CI que rechaza cambiar o sacar un campo existente.
- Consumidor que actualiza el saldo en Redis; lectura de saldo con fallback a la réplica.
- Archivo diario de movimientos y eventos a una carpeta (S3 en producción), comprimido y con nombre por partición y día.
- Limpieza de la bandeja: filas publicadas de más de 3 días, por división diaria.

**Criterios de aceptación**
1. Los criterios de aceptación de [contrato-de-eventos.md](../contrato-de-eventos.md).
2. Dos publicadores arrancados sobre la misma partición: solo uno publica; si se mata, el otro toma el lock en menos de 15 s.
3. Redis caído: la lectura de saldo responde desde la réplica.
4. Un cambio de esquema que renombra un campo hace fallar la verificación de CI.

**Fuera de alcance:** Glue Schema Registry real y S3 real (se usan sus equivalentes locales).

**Prompt**
```text
Lee specs/reglas-y-salvaguardas.md, specs/contrato-de-eventos.md y esta tarea.
Primero se envía y después se marca: nunca al revés. Agrega un test que mate el
publicador entre el envío y la marca y verifique que no hay huecos en secuencia.
```
