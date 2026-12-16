# Bitácora de uso de IA

Las consultas y respuestas están resumidas. Se omitieron valores de credenciales y datos personales. Las decisiones se contrastaron con el comportamiento del laboratorio y los resultados de CI.

| Prompt resumido | Salida de la IA | Decisión | Justificación y evidencia |
|---|---|---|---|
| Mantener el TP enfocado en infraestructura | Ampliar la aplicación a un gestor de hallazgos | Rechazada | Una lista de tareas permite probar las tres capas, los permisos y la persistencia con menos código. |
| Aplicar multi-stage al backend | Compilar Go en una etapa y copiar el binario a Distroless | Aceptada | Docker history y docker top mostraron el binario final y el UID 65532. |
| Elegir una base Nginx con menos privilegios | Usar nginx-unprivileged:alpine como candidata | Modificada | Trivy detectó 26 HIGH y 1 CRITICAL en esa candidata. Se eligió nginx:alpine con actualización de paquetes y UID 101. |
| Endurecer Compose en Ubuntu | Aplicar no-new-privileges a los servicios | Modificada | En el entorno Docker Snap se observó una denegación de AppArmor. Se conservó AppArmor y se omitió la opción en Compose. En Kubernetes se mantuvo allowPrivilegeEscalation en false. |
| Publicar el frontend en Compose | El mapeo inicial enviaba el puerto 8080 del host al 80 del contenedor | Rechazada | El healthcheck interno pasaba pero curl devolvía conexión reiniciada. Docker compose ps mostró 8080→80 y Nginx escuchaba en 8080. Tras corregir a 127.0.0.1:8080:8080, healthz y api/tasks devolvieron 200. |
| Importar imágenes en el clúster local | Usar kind load docker-image con el temporal predeterminado | Modificada | Falló al guardar en /tmp. Definir TMPDIR dentro del directorio personal permitió completar la importación. La entrega usa GHCR. |
| Mantener Kubernetes independiente del motor | Exponer el frontend mediante NodePort y usar ClusterIP para servicios internos | Aceptada | Se probó el acceso por 30080 y el bloqueo de frontend a la IP de PostgreSQL. |
| Resolver los dos hallazgos no-anti-affinity | Documentar una excepción por Deployment | Aceptada | Se acepta la colocación conjunta de réplicas. Se mantuvieron los demás controles del linter. |
| Acelerar el desarrollo del workflow | Omitir temporalmente tres jobs y sus dependencias | Modificada | Se usó en la rama de desarrollo. Antes del merge se restauraron los controles. El PR tuvo seis checks exitosos y publicación omitida. |
| Validar el bloqueo de Trivy con gosu | Reincorporar el binario temporalmente y comparar los reportes | Aceptada | El JSON mostró 25 HIGH y 1 CRITICAL en gosu. Tras retirarlo el análisis pasó con el mismo umbral. |
| Verificar identidad de firma | Probar una firma de la rama de desarrollo contra dos identidades | Aceptada | Cosign devolvió 0 para la rama correcta y 1 al exigir main sobre el mismo digest. |

Los enlaces a las ejecuciones están en el [README](../README.md#pipeline-y-evidencias).
