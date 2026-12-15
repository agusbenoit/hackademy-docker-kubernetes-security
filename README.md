# Hackademy — Docker & Kubernetes Security

Trabajo práctico final de la formación Docker & Kubernetes
Security de Hackademy.

El proyecto implementa una aplicación de gestión de tareas
(To-Do List) basada en una arquitectura de tres capas, con foco
en la seguridad de las imágenes, los contenedores y su despliegue.

## Arquitectura

```mermaid
flowchart TD
    U[Usuario] -->|localhost:8080| F[Nginx]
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
- Límites de CPU, memoria y procesos.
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
- El acceso a la aplicación está limitado a localhost.

### Compatibilidad con Docker Snap

Durante las pruebas realizadas con Docker instalado mediante
Snap se identificó una incompatibilidad entre AppArmor y
la opción `no-new-privileges`.

El kernel registró una denegación durante la transición
entre los perfiles `snap.docker.dockerd` y `docker-default`.

Se decidió conservar AppArmor activo y omitir temporalmente
esa opción en Docker Compose, manteniendo los demás controles
de seguridad.

## Application Preview

![Hackademy Task Manager](docs/images/frontend.png)