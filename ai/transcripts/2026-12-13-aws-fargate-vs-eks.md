# Consulta aparte: AWS Fargate vs EKS (13/12)

Versión legible generada automáticamente desde el export de la app (`2026-12-13-aws-fargate-vs-eks.zip` es el original completo). Incluye los mensajes del usuario y las respuestas de Claude; las llamadas a herramientas aparecen como una línea con 🔧 y su resultado está solo en el zip. El razonamiento interno no se incluye. Único cambio respecto del original: el email del usuario reemplazado por `[email omitido]`. Horas en UTC.

## 🧑 Usuario · 2026-12-13 23:07

explicame AWS Fargate y porque conviene sobre EKS

## 🤖 Claude · 2026-12-13 23:08

# AWS Fargate y por qué puede convenir frente a EKS

Antes de comparar, hay que aclarar algo: **Fargate y EKS no son alternativas del mismo tipo.**

- **EKS** es el **orquestador**: Kubernetes administrado por AWS. Decide qué contenedores corren, dónde y cuántos.
- **Fargate** es el **motor de cómputo**: el lugar donde se ejecutan esos contenedores sin que administres servidores.

Fargate funciona con **ECS** (el orquestador propio de AWS) y también con **EKS**. La comparación que normalmente se quiere hacer es una de estas dos:

1. **ECS + Fargate** frente a **EKS + nodos EC2** (la más común).
2. **EKS + Fargate** frente a **EKS + nodos EC2**.

## Qué es Fargate

Es cómputo **serverless para contenedores**. Indicas cuánta CPU y memoria necesita cada tarea (en ECS) o pod (en EKS), y AWS se encarga del resto:

- **No hay servidores que administrar:** no eliges instancias, no parcheas el sistema operativo, no actualizas AMIs y no ajustas el escalado del clúster.
- **Pagas por lo que pide cada tarea:** se cobra por vCPU y GB de memoria por segundo, mientras la tarea corre.
- **Aislamiento fuerte:** cada tarea o pod corre en su propia micro-VM, sin compartir kernel con otras cargas.
- **Escala por tarea:** si necesitas 10 contenedores más, se crean 10 tareas, sin pensar en si caben en los nodos.

## Por qué ECS + Fargate suele convenir frente a EKS

| Aspecto | ECS + Fargate | EKS + EC2 |
|---|---|---|
| Curva de aprendizaje | Baja: conceptos de AWS (task definitions, services) | Alta: Kubernetes, YAML, Helm, RBAC, CNI, etc. |
| Costo fijo | Ninguno por el orquestador | Unos $0.10/hora por clúster (~$73/mes) más los nodos |
| Operación | Casi nula | Actualizar versiones de K8s, nodos, add-ons y autoscaler |
| Seguridad | Aislamiento por tarea; la superficie de ataque la gestiona AWS | Tú aseguras los nodos y la configuración del clúster |
| Equipo necesario | Un equipo pequeño de devs basta | Conviene tener a alguien con experiencia en Kubernetes o plataforma |
| Integración con AWS | Nativa (IAM por tarea, ALB, CloudWatch) | Buena, pero con controladores adicionales |

**En resumen:** si tu equipo es pequeño, corre microservicios o APIs normales y no necesita Kubernetes en sí, ECS + Fargate te da contenedores en producción con mucho menos trabajo de operación y sin costo fijo de clúster.

## Cuándo **no** conviene Fargate (y EKS o EC2 gana)

- **Cargas grandes y constantes:** por recurso, Fargate es más caro que EC2. Con uso alto y estable (sobre todo con Savings Plans o Spot), los nodos EC2 salen más baratos.
- **GPUs o hardware especial:** Fargate no ofrece GPU.
- **Necesidades de Kubernetes avanzado:** DaemonSets, contenedores privilegiados, operadores o service meshes complejos. EKS sobre Fargate no soporta DaemonSets ni contenedores privilegiados.
- **Portabilidad multi-cloud:** si quieres llevarte la misma plataforma a GCP, Azure u on-premise, Kubernetes es el estándar.
- **Tareas muy grandes:** Fargate tiene un tope por tarea (16 vCPU y 120 GB de RAM).
- **Arranque rápido:** una tarea de Fargate tarda más en arrancar que un contenedor en un nodo ya caliente, porque tiene que crear la micro-VM y descargar la imagen.
- **Ecosistema:** si ya usas herramientas de Kubernetes (Argo CD, Helm charts, Karpenter), EKS encaja mejor.

## Regla práctica

- **Empiezas, el equipo es pequeño o no tienes un equipo de plataforma:** usa **ECS + Fargate**.
- **Ya usas Kubernetes, necesitas su ecosistema o portabilidad, o tienes cargas grandes y constantes:** usa **EKS**. Puedes combinarlo con Fargate para algunos pods, o usar **EKS Auto Mode**, que reduce bastante la administración de nodos.
- **Lo que más importa es el costo y la carga es estable y alta:** usa **EC2** (con ECS o EKS) con Savings Plans o Spot.

Si me cuentas qué tipo de aplicación tienes y cómo es tu equipo, te digo cuál opción te conviene en tu caso.

