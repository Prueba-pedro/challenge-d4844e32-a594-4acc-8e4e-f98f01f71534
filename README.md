# Despliegue de una plataforma de microservicios con Kubernetes

En un entorno de banca digital, se requiere desplegar una plataforma de microservicios utilizando Kubernetes, Helm, GitOps con ArgoCD y monitoreo con Prometheus y Grafana. La plataforma debe soportar un tráfico de 10 000 solicitudes por segundo con un tiempo de respuesta promedio de 200ms. Los microservicios deben ser desplegados de manera idempotente y el sistema debe ser capaz de recuperarse automáticamente de caídas temporales en los servicios downstream.

## Informacion General

| Campo | Valor |
|-------|-------|
| **Tema** | Kubernetes DevOps |
| **Nivel** | advanced-l2 |
| **Tipo** | practical |
| **Tiempo estimado** | 4 horas |

## Fases del Reto

### Fase 0: Configuración del Proyecto

**Objetivo:** Obtener el proyecto base funcional enviando el Código Base a un asistente de IA, que lo analizará, corregirá errores y generará un ZIP listo para usar.

**Tiempo estimado:** 15-30 minutos

**Instrucciones:**

- Asegúrate de tener instalado para ejecutar el proyecto: Un IDE o editor de código.
- Copia todo el contenido del campo **Código Base** de este reto — incluyendo el texto de instrucciones que aparece al inicio.
- Abre un asistente de IA (Claude en claude.ai, ChatGPT o Gemini — se recomienda Claude), pega el contenido copiado en el chat y envíalo.
- El asistente analizará los archivos, corregirá errores y generará un archivo ZIP descargable. Descárgalo y extráelo en la carpeta donde quieras trabajar.
- Verifica que el proyecto arranca sin errores.

**Entregable:** El proyecto compila/arranca sin errores.

<details>
<summary>Pistas de conocimiento</summary>

- Copia el Código Base completo incluyendo el texto de instrucciones al inicio — esas instrucciones le indican al asistente exactamente qué hacer con los archivos.
- Si el asistente no genera el ZIP automáticamente al terminar el análisis, escríbele: "genera el ZIP ahora".
- Si el proyecto tiene errores al arrancar, comparte el mensaje de error con el mismo asistente para que lo corrija.

</details>

### Fase 1: Configuración inicial de Kubernetes

**Objetivo:** Configurar un cluster de Kubernetes y desplegar un microservicio básico.

**Tiempo estimado:** 1 hora

**Instrucciones:**

- Configurar un cluster de Kubernetes en un entorno de prueba.
- Desplegar un microservicio básico utilizando Helm.
- Verificar que el microservicio esté accesible y responda correctamente a las solicitudes.

**Entregable:** Cluster de Kubernetes configurado y microservicio básico desplegado.

<details>
<summary>Pistas de conocimiento</summary>

- Considera los recursos necesarios para el cluster y los microservicios.
- Piensa en la idempotencia del despliegue.

</details>

### Fase 2: Implementación de GitOps con ArgoCD

**Objetivo:** Configurar ArgoCD para gestionar el despliegue de microservicios.

**Tiempo estimado:** 1 hora

**Instrucciones:**

- Configurar ArgoCD para sincronizar los microservicios con el repositorio de código.
- Verificar que los cambios en el código se reflejen automáticamente en el cluster de Kubernetes.

**Entregable:** ArgoCD configurado y sincronizando los microservicios con el repositorio de código.

<details>
<summary>Pistas de conocimiento</summary>

- Considera la frecuencia de sincronización y los posibles conflictos.
- Piensa en la recuperación automática de errores en el despliegue.

</details>

### Fase 3: Configuración de monitoreo con Prometheus y Grafana

**Objetivo:** Configurar Prometheus y Grafana para monitorear la plataforma de microservicios.

**Tiempo estimado:** 1 hora

**Instrucciones:**

- Configurar Prometheus para recolectar métricas de los microservicios.
- Configurar Grafana para visualizar las métricas recolectadas por Prometheus.
- Verificar que las métricas se actualicen en tiempo real y sean visibles en Grafana.

**Entregable:** Prometheus y Grafana configurados y monitoreando la plataforma de microservicios.

<details>
<summary>Pistas de conocimiento</summary>

- Considera las métricas más relevantes para el negocio.
- Piensa en la visualización efectiva de las métricas.

</details>

### Fase 4: Optimización y refactorización

**Objetivo:** Optimizar y refactorizar la plataforma de microservicios para mejorar el rendimiento y la escalabilidad.

**Tiempo estimado:** 1 hora

**Instrucciones:**

- Identificar y corregir cuellos de botella en la plataforma.
- Refactorizar el código de los microservicios para mejorar la escalabilidad.
- Verificar que el rendimiento y la escalabilidad hayan mejorado.

**Entregable:** Plataforma de microservicios optimizada y refactorizada.

<details>
<summary>Pistas de conocimiento</summary>

- Considera el uso de patrones de diseño para mejorar la escalabilidad.
- Piensa en la monitorización continua para identificar nuevos cuellos de botella.

</details>

## Dimensiones Evaluadas

- **queEs**: ¿Qué es Kubernetes y para qué se utiliza en este contexto?
- **paraQueSirve**: ¿Para qué sirve ArgoCD en el despliegue de microservicios?
- **comoSeUsa**: ¿Cómo se utiliza Prometheus y Grafana para monitorear la plataforma de microservicios?
- **erroresComunes**: ¿Qué errores comunes puedes encontrar al desplegar microservicios con Kubernetes y cómo los manejas?
- **queDecisionesImplica**: ¿Qué decisiones implica la optimización y refactorización de la plataforma de microservicios?

## Criterios de Evaluacion

- Configuración correcta de un cluster de Kubernetes y despliegue de un microservicio básico.
- Configuración correcta de ArgoCD para gestionar el despliegue de microservicios.
- Configuración correcta de Prometheus y Grafana para monitorear la plataforma de microservicios.
- Optimización y refactorización efectiva de la plataforma de microservicios.

---

*Reto generado automaticamente por Challenge Generator - Pragma*
