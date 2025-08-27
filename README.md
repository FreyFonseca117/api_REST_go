# API REST en Go con GORM

Una API REST moderna construida con Go, Gin y GORM para MySQL.

## 🚀 Características

- **Framework**: Gin para el servidor web
- **ORM**: GORM para manejo de base de datos
- **Base de datos**: MySQL
- **Arquitectura**: MVC (Model-View-Controller)
- **Operaciones**: CRUD completo para usuarios
- **Auto-migración**: Las tablas se crean automáticamente
- **Soft Delete**: Eliminación suave de registros
- **Validaciones**: Integradas con Gin validator

## 📁 Estructura del Proyecto

```
api_rest_go/
├── config/          # Configuraciones
├── controllers/     # Controladores (lógica de negocio)
├── database/        # Conexión a base de datos con GORM
├── models/          # Modelos de datos con tags GORM
├── routes/          # Definición de rutas
├── main.go          # Punto de entrada
├── go.mod           # Dependencias
└── README.md        # Documentación
```

## 🛠️ Instalación

1. **Clonar el repositorio**
   ```bash
   git clone <tu-repositorio>
   cd api_rest_go
   ```

2. **Instalar dependencias**
   ```bash
   go mod tidy
   ```

3. **Configurar base de datos**
   - Crear base de datos MySQL llamada `myapi`
   - Configurar variables de entorno (opcional):
     ```bash
     export DB_HOST=127.0.0.1
     export DB_PORT=3306
     export DB_USER=root
     export DB_PASSWORD=tu_password
     export DB_NAME=myapi
     ```

4. **Ejecutar la aplicación**
   ```bash
   go run main.go
   ```

   **¡Las tablas se crearán automáticamente!** 🎉

## 📡 Endpoints

### Usuarios

- `GET /users` - Obtener todos los usuarios
- `GET /users/:id` - Obtener usuario por ID
- `POST /users` - Crear nuevo usuario
- `PUT /users/:id` - Actualizar usuario
- `DELETE /users/:id` - Eliminar usuario (soft delete)

### Ejemplo de uso

**Crear usuario:**
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "Juan",
    "last_name": "Pérez",
    "age": 25,
    "email": "juan@example.com"
  }'
```

**Obtener todos los usuarios:**
```bash
curl http://localhost:8080/users
```

**Actualizar usuario:**
```bash
curl -X PUT http://localhost:8080/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "Juan Carlos",
    "last_name": "Pérez",
    "age": 26,
    "email": "juancarlos@example.com"
  }'
```

## 🔧 Configuración

El proyecto usa variables de entorno para la configuración de la base de datos. Si no se configuran, usa valores por defecto:

- `DB_HOST`: 127.0.0.1
- `DB_PORT`: 3306
- `DB_USER`: root
- `DB_PASSWORD`: password
- `DB_NAME`: myapi

## 🗄️ Estructura de la Base de Datos

GORM creará automáticamente la tabla `users` con la siguiente estructura:

```sql
CREATE TABLE users (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    first_name VARCHAR(255) NOT NULL,
    last_name VARCHAR(255) NOT NULL,
    age INT NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);
```

## ✨ Ventajas de GORM

- **Auto-migración**: Las tablas se crean automáticamente
- **Soft Delete**: Los registros no se eliminan físicamente
- **Validaciones**: Integradas en los modelos
- **Consultas simples**: No más SQL manual
- **Timestamps automáticos**: created_at y updated_at se manejan automáticamente
- **Logging**: Consultas SQL visibles en consola

## 📝 Notas

- La aplicación corre en el puerto 8080 por defecto
- Se recomienda usar un archivo `.env` para las variables de entorno en producción
- GORM incluye logging de consultas SQL para desarrollo
- Los IDs ahora son auto-incrementales (no necesitas especificarlos)
- Soft delete está habilitado por defecto
