# Hackademy — Docker & Kubernetes Security

Trabajo práctico final de la formación Docker & Kubernetes
Security de Hackademy.

El proyecto implementa una aplicación de gestión de tareas
(To-Do List) basada en una arquitectura de tres capas, con foco
en la seguridad de las imágenes, los contenedores y su despliegue.

[Compose](#despliegue-con-docker-compose) · [Kubernetes](#despliegue-en-kubernetes) · [Imágenes y firmas](#imágenes-publicadas-y-firmas) · [Pipeline](#pipeline-y-evidencias) · [Bitácora de IA](docs/bitacora-ia.md)

Para probar las imágenes evaluadas usá Kubernetes. Compose permite reconstruir el proyecto desde el código local. Ambos entornos mantienen datos independientes.

## Arquitectura

```mermaid
flowchart TD
    U[Usuario] -->|Compose 8080 o NodePort 30080| F[Nginx]
    F -->|HTTP 8080| A[Go REST API]
    A -->|TCP 5432| D[(PostgreSQL)]
    D --> V[(Persistent Volume)]
```

| Componente | Tecnología | Puerto interno |
|---|---|---|
| Frontend | Nginx Alpine | 8080 |
| Backend | Go + Distroless | 8080 |
| Database | PostgreSQL 17 Alpine | 5432 |

## Estructura del repositorio

| Directorio | Descripción |
|---|---|
| `frontend/` | Interfaz web y configuración de Nginx |
| `api/` | API REST desarrollada en Go |
| `database/` | PostgreSQL y scripts de inicialización |
| `scripts/` | Scripts auxiliares |
| `kubernetes/` | Manifiestos de Kubernetes |
| `docs/` | Documentación y evidencias |
| `.github/workflows/` | Pipelines de CI/CD |

## Controles de seguridad implementados

- Ejecución de contenedores con usuarios non-root.
- Imágenes base fijadas mediante SHA256 digest.
- Multi-stage build para la API.
- Imagen Distroless para el runtime de Go.
- Eliminación de dependencias innecesarias.
- Actualización de paquetes vulnerables.
- Root filesystem de solo lectura.
- Eliminación de Linux capabilities.
- Segmentación de redes.
- Gestión de secretos mediante archivos.
- Límites de CPU y memoria.
- Healthchecks.
- Principio de mínimo privilegio en PostgreSQL.

## Imágenes

| Componente | Imagen local | UID |
|---|---|---|
| Frontend | hackademy-frontend:0.2.0 | 101 |
| API | hackademy-api:0.3.0 | 65532 |
| Database | hackademy-postgres:0.3.0 | 70 |

## Despliegue con Docker Compose

### Prerrequisitos

- Linux con Docker Engine.
- Docker Compose con soporte para `--wait`.
- Git.
- Bash.
- OpenSSL.
- GNU coreutils.
- Permisos para ejecutar Docker y sudo.
- Puerto TCP 8080 disponible.

El despliegue fue probado en Ubuntu sobre arquitectura amd64.

### 1. Clonar el repositorio

```bash
git clone https://github.com/agusbenoit/hackademy-docker-kubernetes-security.git
cd hackademy-docker-kubernetes-security
```

### 2. Generar los secretos

```bash
./scripts/generate-secrets.sh
```

El script genera dos credenciales independientes utilizando
OpenSSL y configura los permisos necesarios para los
contenedores.

| Archivo | Propósito |
|---|---|
| `secrets/postgres_password` | Administrador de PostgreSQL |
| `secrets/todo_app_password` | Usuario de aplicación |

Las credenciales se almacenan localmente y están excluidas
del control de versiones mediante `.gitignore`.

El script conserva las credenciales existentes para evitar
inconsistencias con bases de datos previamente inicializadas.

### 3. Validar la configuración

```bash
docker compose config --quiet
```

### 4. Construir y desplegar

```bash
docker compose up -d --build --wait
```

### 5. Verificar el estado

```bash
docker compose ps
```

### 6. Acceder a la aplicación

Abrir http://localhost:8080 desde el navegador.

## Pruebas funcionales

### Verificar disponibilidad del frontend

```bash
curl -i http://localhost:8080/healthz
```

### Listar tareas

```bash
curl -i http://localhost:8080/api/tasks
```

### Crear una tarea

```bash
curl -i -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Hackademy Security"}'
```

## Endpoints

| Método | Endpoint | Descripción |
|---|---|---|
| GET | `/api/tasks` | Listar tareas |
| POST | `/api/tasks` | Crear tarea |
| PATCH | `/api/tasks/{id}` | Actualizar estado |
| DELETE | `/api/tasks/{id}` | Eliminar tarea |

La API también dispone de endpoints internos `/healthz`
y `/readyz` para verificar su estado y la disponibilidad
de PostgreSQL.

## Segmentación de red

Se implementan dos redes Docker independientes.

| Red | Servicios | Configuración |
|---|---|---|
| frontend | Frontend y API | Bridge |
| backend | API y Database | Bridge internal |

Únicamente el frontend publica un puerto en la interfaz
de loopback del host.

| Origen | Destino | Puerto | Resultado esperado |
|---|---|---|---|
| Usuario | Frontend | 8080 | Permitido |
| Frontend | API | 8080 | Permitido |
| API | PostgreSQL | 5432 | Permitido |
| Frontend | PostgreSQL | 5432 | Bloqueado |

## Persistencia

PostgreSQL utiliza un volumen nombrado `postgres_data`.

Los datos se conservan durante la eliminación y recreación
de los contenedores.

## Operación

### Consultar logs

```bash
docker compose logs -f
```

### Detener el despliegue

```bash
docker compose down
```

### Eliminar el despliegue y sus datos

> Advertencia: este comando elimina los volúmenes y los
> datos persistentes de PostgreSQL.

```bash
docker compose down -v
```

## Consideraciones de seguridad

La aplicación está diseñada para un entorno académico local.

- No implementa autenticación de usuarios finales.
- La comunicación HTTP y la conexión a PostgreSQL no
  utilizan TLS.
- Los secretos locales requieren protección mediante
  permisos del sistema operativo.
- Compose publica el frontend en loopback. En Kubernetes se debe restringir el acceso al NodePort desde la red del laboratorio.

### Compatibilidad con Docker Snap

Durante las pruebas realizadas con Docker instalado mediante
Snap se identificó una incompatibilidad entre AppArmor y
la opción `no-new-privileges`.

El kernel registró una denegación durante la transición
entre los perfiles `snap.docker.dockerd` y `docker-default`.

Se decidió conservar AppArmor activo y omitir temporalmente
esa opción en Docker Compose, manteniendo los demás controles
de seguridad.

## Vista de la aplicación

![Hackademy Task Manager](docs/images/frontend.png)

## Imágenes publicadas y firmas

La entrega usa el [commit 619c5a5](https://github.com/agusbenoit/hackademy-docker-kubernetes-security/commit/619c5a5632e44bb6f07283590f20d29f1feed8b9) del run #10. Las tres imágenes comparten el tag `sha-619c5a5632e44bb6f07283590f20d29f1feed8b9`. Los manifiestos fijan el digest publicado. Un build posterior puede producir otro digest.

| Paquete en GHCR | Referencia por digest |
|---|---|
| [frontend](https://github.com/agusbenoit/hackademy-docker-kubernetes-security/pkgs/container/hackademy-frontend) | `ghcr.io/agusbenoit/hackademy-frontend@sha256:a9462716fcc82e72e879223833365d31954602c5a31f6c24572e2f51304df9b0` |
| [api](https://github.com/agusbenoit/hackademy-docker-kubernetes-security/pkgs/container/hackademy-api) | `ghcr.io/agusbenoit/hackademy-api@sha256:94928596d4da043a093ef5b0bc64e0f0563ebcc268a9722b7399929c914278fa` |
| [postgres](https://github.com/agusbenoit/hackademy-docker-kubernetes-security/pkgs/container/hackademy-postgres) | `ghcr.io/agusbenoit/hackademy-postgres@sha256:c624ed72be4f32cfee299b8ef2cf8874c4251b74a6e5f3cf67fbdd63c2f95584` |

### Verificar las tres firmas antes del despliegue

Desde la raíz del repo, con Bash, Cosign 3.1.5 y Docker, ejecutá el bloque completo. Lee las referencias de los manifiestos de entrega. Si una firma falla, se detiene antes de descargar esa imagen. El resultado esperado son tres líneas `OK`.

```bash
(
  set -euo pipefail
  identity='https://github.com/agusbenoit/hackademy-docker-kubernetes-security/.github/workflows/devsecops.yml@refs/heads/main'
  issuer='https://token.actions.githubusercontent.com'
  for manifest in kubernetes/{frontend,api}/deployment.yaml kubernetes/database/statefulset.yaml; do
    image=$(grep -oE 'ghcr\.io/agusbenoit/hackademy-(frontend|api|postgres)@sha256:[a-f0-9]{64}' "$manifest")
    cosign verify --certificate-identity "$identity" \
      --certificate-oidc-issuer "$issuer" "$image"
    docker pull "$image"
    echo "OK $image"
  done
)
```

La identidad fija el repo, workflow y rama admitidos. La prueba negativa exigió `main` a una imagen firmada desde `feat/devsecops-pipeline`. Cosign rechazó la identidad con código 1. La verificación se realiza en CI y de forma manual. El clúster no exige firmas mediante un controlador de admisión.

## Despliegue en Kubernetes

Usá el clon con los manifiestos actualizados. Para este laboratorio necesitás nodos Linux amd64 con acceso a GHCR, kubectl configurado, permisos para crear el namespace y sus recursos, Pod Security Admission, un CNI que aplique NetworkPolicy y una StorageClass predeterminada para un PVC RWO de 1 GiB. Reservá el NodePort 30080 en una red de confianza.

### 1. Preparar el entorno

```bash
kubectl config current-context
kubectl get nodes
kubectl get storageclass
kubectl -n kube-system get pods -l k8s-app=kube-dns
```

Confirmá el contexto antes de continuar. La política de DNS espera ese selector en kube-system y permite TCP y UDP 53. Si el clúster usa otro DNS, adaptá [allow-dns.yaml](kubernetes/network-policies/allow-dns.yaml) al destino real.

```bash
kubectl apply -f kubernetes/namespace.yaml
kubectl -n hackademy apply -f kubernetes/network-policies/default-deny.yaml
kubectl -n hackademy apply -f kubernetes/network-policies/
```

### 2. Crear los secretos una sola vez

Para una instalación nueva, generá los archivos con los prerrequisitos de Compose. El script consulta volúmenes de Docker, incluso si solo desplegás Kubernetes. Si ya existen los dos Secrets y el PVC, omití este bloque. Cambiar el archivo o el Secret no cambia la contraseña de un rol ya creado.

```bash
./scripts/generate-secrets.sh
kubectl -n hackademy create secret generic postgres-admin \
  --from-file=postgres_password=secrets/postgres_password
kubectl -n hackademy create secret generic postgres-app \
  --from-file=todo_app_password=secrets/todo_app_password
```

La base recibe ambas credenciales para inicializar los roles. La API solo monta la de `todo_app`. El frontend no recibe credenciales. Los archivos locales contienen contraseñas legibles, con directorio 0700 y archivos 0640, grupo 70. Mantenelos fuera de Git. El cifrado de Secrets en reposo depende del clúster.

### 3. Desplegar en orden

```bash
(
  set -e
  kubectl -n hackademy apply -f kubernetes/database/
  kubectl -n hackademy rollout status statefulset/database --timeout=180s
  kubectl -n hackademy apply -f kubernetes/api/
  kubectl -n hackademy rollout status deployment/api --timeout=180s
  kubectl -n hackademy apply -f kubernetes/frontend/
  kubectl -n hackademy rollout status deployment/frontend --timeout=180s
)
kubectl -n hackademy get pods,svc,pvc,networkpolicy
kubectl -n hackademy get pods -o custom-columns='POD:.metadata.name,READY:.status.containerStatuses[0].ready,IMAGE:.spec.containers[0].image'
```

Se esperan dos Pods de frontend, dos de API y uno de PostgreSQL listos, los tres componentes con referencias GHCR por digest y el PVC en `Bound`. Si hay problemas, revisá `kubectl -n hackademy describe pod NOMBRE` y los eventos. Los scripts de inicialización se ejecutan al crear la base sobre almacenamiento vacío.

### 4. Probar el acceso

El Service frontend expone TCP 30080 en los nodos alcanzables. En el laboratorio se mapeó a 127.0.0.1:30080 fuera del repositorio. Reemplazá 127.0.0.1 por la IP accesible del nodo si corresponde.

```bash
BASE=http://127.0.0.1:30080
curl -fsSi "$BASE/healthz"
curl -fsSi "$BASE/api/tasks"
```

Si el nodo no es accesible, ejecutá en otra terminal `kubectl -n hackademy port-forward svc/frontend 18080:8080` y usá `BASE=http://127.0.0.1:18080`. Este acceso alternativo permite probar la aplicación sin evaluar el NodePort.

### 5. Comprobar el aislamiento

El namespace aplica el perfil Restricted. Los Pods usan usuarios sin privilegios, seccomp RuntimeDefault, raíz de solo lectura, capacidades eliminadas y token de ServiceAccount deshabilitado. El StatefulSet usa un servicio headless para su identidad. La API accede a PostgreSQL por ClusterIP.

| Origen | Destino admitido | Protocolo |
|---|---|---|
| Clientes con acceso al NodePort | Frontend | TCP 8080 en el Pod |
| Frontend | API | TCP 8080 |
| API | Database | TCP 5432 |
| Frontend y API | DNS | UDP y TCP 53 |

La política de entrada al frontend admite cualquier origen en ese puerto. Limitá el acceso a los nodos. Para validar la segmentación, compará una consulta permitida con una conexión directa a la IP de la base.

```bash
DB_IP=$(kubectl -n hackademy get pod database-0 -o jsonpath='{.status.podIP}')
kubectl -n hackademy exec deployment/frontend -- wget -T 3 -qO- http://api:8080/api/tasks
kubectl -n hackademy exec deployment/frontend -- nc -w 3 -zv "$DB_IP" 5432
```

La primera devuelve JSON. La segunda debe quedar bloqueada. En el laboratorio terminó por timeout. Una conexión exitosa requiere revisar el CNI y las políticas. Resolver un nombre por DNS no implica acceso al puerto.

## Pipeline y evidencias

[Workflow](.github/workflows/devsecops.yml) · [Historial](https://github.com/agusbenoit/hackademy-docker-kubernetes-security/actions/workflows/devsecops.yml) · [Run exitoso #10](https://github.com/agusbenoit/hackademy-docker-kubernetes-security/actions/runs/49692887171)

1. Gitleaks inspecciona el historial. Hadolint revisa los Dockerfiles y Kube-linter los manifiestos. Los Deployments de API y frontend exceptúan únicamente `no-anti-affinity` porque el laboratorio admite réplicas en un mismo nodo.
2. La matriz construye tres imágenes y exporta cada una con docker save. Trivy 0.77.0 analiza los archivos con `--scanners vuln --severity HIGH,CRITICAL --exit-code 1`. Cada job conserva su JSON aunque el análisis encuentre vulnerabilidades. Las otras imágenes continúan por `fail-fast: false`.
3. Tras un análisis exitoso, Trivy genera un SBOM CycloneDX del mismo archivo. El workflow comprueba el formato y que existan componentes. Los JSON y SBOM se conservan 30 días en Actions.
4. Solo un push a main con la matriz aprobada habilita la publicación. El job carga los archivos temporales, usa GITHUB_TOKEN con escritura de paquetes y firma por digest con Cosign y OIDC. La firma se verifica después del push. Un fallo de firma puede dejar una imagen publicada sin verificar.

### Prueba del bloqueo

| Ejecución | HIGH | CRITICAL | Resultado |
|---|---:|---:|---|
| [Con gosu](https://github.com/agusbenoit/hackademy-docker-kubernetes-security/actions/runs/49687447295) | 25 | 1 | Trivy devolvió 1 |
| [Remediación](https://github.com/agusbenoit/hackademy-docker-kubernetes-security/actions/runs/49688150329) | 0 | 0 | PostgreSQL aprobado |

El [JSON de la prueba](https://github.com/agusbenoit/hackademy-docker-kubernetes-security/actions/runs/49687447295/artifacts/16948757214) atribuyó los 26 hallazgos a la biblioteca estándar de Go v1.24.6 en gosu. PostgreSQL inicia como UID 70 y puede prescindir de esa herramienta. Se retiró del filesystem final y se mantuvo el umbral del scanner. El resultado representa la base de vulnerabilidades disponible en esa ejecución.

### Reportes de la entrega

Los enlaces siguientes corresponden al run #10. GitHub puede solicitar inicio de sesión para descargar los artifacts. Para guardar los seis originales y generar el PDF de resultados, ejecutá `python3 scripts/evidencias.py` con GitHub CLI autenticado y ReportLab instalado. El destino es `docs/evidencias/49692887171/`.

| Imagen | Trivy JSON | CycloneDX |
|---|---|---|
| frontend | [trivy](https://github.com/agusbenoit/hackademy-docker-kubernetes-security/actions/runs/49692887171/artifacts/16952066335) | [sbom](https://github.com/agusbenoit/hackademy-docker-kubernetes-security/actions/runs/49692887171/artifacts/16951267447) |
| api | [trivy](https://github.com/agusbenoit/hackademy-docker-kubernetes-security/actions/runs/49692887171/artifacts/16949854702) | [sbom](https://github.com/agusbenoit/hackademy-docker-kubernetes-security/actions/runs/49692887171/artifacts/16951950562) |
| postgres | [trivy](https://github.com/agusbenoit/hackademy-docker-kubernetes-security/actions/runs/49692887171/artifacts/16952350703) | [sbom](https://github.com/agusbenoit/hackademy-docker-kubernetes-security/actions/runs/49692887171/artifacts/16952350717) |
