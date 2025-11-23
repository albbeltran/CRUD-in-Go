# Sistema de Control Escolar API

## Descripción
Una API RESTful para gestión escolar desarrollada en Go, que permite administrar estudiantes, materias y calificaciones.

## Requisitos
- Go
- SQLite3
- Conexión a Internet para instalar dependencias

## Instalación

### Clonar el Repositorio
```bash
git clone https://github.com/tu-usuario/school-management-api.git
cd school-management-api
```

### Instalar Dependencias
```bash
go mod tidy
```

## Ejecución del Proyecto
```bash
go run cmd/main.go
```

El servidor se iniciará en `http://localhost:3030`

## Endpoints de la API

### Estudiantes
- `GET /api/students/`: Listar todos los estudiantes
- `POST /api/students/`: Crear un nuevo estudiante
- `GET /api/students/{id}`: Obtener un estudiante específico
- `PUT /api/students/{id}`: Actualizar un estudiante
- `DELETE /api/students/{id}`: Eliminar un estudiante

### Materias
- `GET /api/subjects/`: Listar todas las materias
- `POST /api/subjects/`: Crear una nueva materia
- `GET /api/subjects/{id}`: Obtener una materia específica
- `PUT /api/subjects/{id}`: Actualizar una materia
- `DELETE /api/subjects/{id}`: Eliminar una materia

### Calificaciones
- `POST /api/grades/`: Crear una nueva calificación
- `PUT /api/grades/{id}`: Actualizar una calificación
- `DELETE /api/grades/{id}`: Eliminar una calificación
- `GET /api/grades/{grade_id}/student/{student_id}`: Obtener calificación específica
- `GET /api/grades/student/{student_id}`: Listar calificaciones de un estudiante

## Ejemplos de Peticiones con cURL

### Estudiantes
```bash
# Crear estudiante
curl -X POST http://localhost:3030/api/students/ \
     -H "Content-Type: application/json" \
     -d '{"name":"Juan Pérez","group":"A","email":"juan.perez@example.com"}'

# Obtener todos los estudiantes
curl http://localhost:3030/api/students/

# Obtener estudiante específico
curl http://localhost:3030/api/students/1
```

### Materias
```bash
# Crear materia
curl -X POST http://localhost:3030/api/subjects/ \
     -H "Content-Type: application/json" \
     -d '{"name":"Matemáticas"}'

# Obtener todas las materias
curl http://localhost:3030/api/subjects/
```

### Calificaciones
```bash
# Crear calificación
curl -X POST http://localhost:3030/api/grades/ \
     -H "Content-Type: application/json" \
     -d '{"student_id":1,"subject_id":1,"grade":8.5}'

# Obtener calificaciones de un estudiante
curl http://localhost:3030/api/grades/student/1
```

## Estructura del Proyecto
```
school-management-api/
│
├── cmd/
│   ├── main.go          # Punto de entrada de la aplicación
│   ├── database/         # Configuración de base de datos
│   ├── handlers/         # Manejadores de solicitudes HTTP
│   ├── models/           # Definiciones de modelos de datos
│   └── repositories/     # Lógica de acceso a datos
│
├── routes/               # Definición de rutas de la API
├── data/                 # Directorio de base de datos
└── go.mod               # Administración de dependencias
```