# 📚 API REST de Gestión de Libros en Go

## Descripción del Proyecto

Este proyecto es una **API REST** desarrollada en **Go** para gestionar una colección de libros. El objetivo principal es aprender los fundamentos de Go mientras se implementan buenas prácticas de arquitectura de software, específicamente el **Repository Pattern**.

La API permite realizar operaciones CRUD (Create, Read, Update, Delete) sobre una base de datos de libros, implementando una arquitectura limpia y escalable que separa las responsabilidades y facilita el testing y mantenimiento del código.

## 🚀 Tecnologías Utilizadas

- **Go 1.25.5**: Lenguaje de programación principal
- **SQLite**: Base de datos ligera y embebida
- **database/sql**: Driver nativo de Go para manejo de bases de datos
- **github.com/mattn/go-sqlite3**: Driver SQLite3 para Go
- **net/http**: Servidor HTTP nativo de Go
- **encoding/json**: Serialización/deserialización JSON nativa

### ¿Por qué estas tecnologías?

- **Sin ORM**: Para entender realmente cómo funcionan las bases de datos y el SQL
- **SQLite**: Base de datos simple, perfecta para aprender sin complicaciones de setup
- **Librerías nativas de Go**: Para aprender el lenguaje sin depender de frameworks externos

## 🎥 Curso de Referencia

Este proyecto está basado en el siguiente curso de YouTube:

<div align="center">
  <a href="https://youtu.be/ID9NZ88JeOE">
    <img src="https://img.youtube.com/vi/ID9NZ88JeOE/maxresdefault.jpg" alt="Curso API REST en Go" width="560">
  </a>
</div>

**O si preferís el embed completo:**

```html
<iframe width="560" height="315" 
src="https://www.youtube.com/embed/ID9NZ88JeOE" 
title="API REST en Go - Repository Pattern" 
frameborder="0" 
allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share" 
allowfullscreen>
</iframe>
```

[**🔗 Ver curso completo en YouTube**](https://youtu.be/ID9NZ88JeOE)

## 🏗️ Arquitectura del Proyecto

### Repository Pattern

El **Repository Pattern** es un patrón de diseño que encapsula la lógica necesaria para acceder a las fuentes de datos. Centraliza la funcionalidad de acceso a datos común, proporcionando un mejor mantenimiento y desacoplando la infraestructura o tecnología utilizada para acceder a las bases de datos desde el dominio del modelo.

#### ¿Por qué Repository Pattern?

1. **Separación de responsabilidades**: El dominio no sabe nada sobre cómo se persisten los datos
2. **Testabilidad**: Podés mockear fácilmente el repositorio para testing
3. **Flexibilidad**: Cambiar de SQLite a PostgreSQL solo requiere cambiar la implementación del repositorio
4. **Reutilización**: La lógica de negocio puede reutilizar diferentes implementaciones del repositorio

### Estructura Actual del Proyecto

```
📦 Api-Rest-books/
├── 📄 main.go                      # Punto de entrada - configuración y servidor HTTP
├── 📄 go.mod                       # Dependencias del proyecto
├── 📄 books.db                     # Base de datos SQLite (generada automáticamente)
└── 📁 internal/
    ├── 📁 model/
    │   └── book.go                 # Entidad Book del dominio
    ├── 📁 services/
    │   └── book_service.go         # Lógica de negocio y validaciones
    ├── 📁 store/
    │   └── book_store.go           # Repository - interface y implementación SQLite
    └── 📁 transport/
        └── book_handler.go         # Handlers HTTP - entrada de la API
```

### Flujo de Datos Implementado

```
HTTP Request → Handler → Service → Store (Repository) → SQLite Database
                ↓
HTTP Response ← Handler ← Service ← Store (Repository) ← SQLite Database
```

#### Explicación de las capas implementadas:

1. **Transport/Handler**: Reciben peticiones HTTP, parsean JSON, y delegan a servicios
2. **Services**: Contienen validaciones de negocio (título y autor no vacíos)
3. **Store (Repository)**: Interface y implementación SQLite para acceso a datos
4. **Model**: Entidad Book simple (ID, Title, Author)

### Principios Aplicados

- **Dependency Inversion**: Services depende de la interface Store, no de la implementación concreta
- **Single Responsibility**: Cada capa tiene una responsabilidad específica
- **Interface Segregation**: Interface Store con métodos específicos para operaciones CRUD

## 📊 Modelo de Datos

### Entidad Book

```go
type Book struct {
    ID     int    `json:"id"`
    Title  string `json:"title"`
    Author string `json:"author"`
}
```

### Esquema de Base de Datos (SQLite)

```sql
CREATE TABLE IF NOT EXISTS books (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    author TEXT NOT NULL
);
```

## 🔌 Endpoints de la API

| Método | Endpoint      | Descripción              | Implementado |
|--------|---------------|--------------------------|--------------|
| GET    | `/books`      | Obtener todos los libros | ✅           |
| GET    | `/books/{id}` | Obtener libro por ID     | ✅           |
| POST   | `/books`      | Crear un nuevo libro     | ✅           |
| PUT    | `/books/{id}` | Actualizar libro         | ✅           |
| DELETE | `/books/{id}` | Eliminar libro           | ✅           |

### Ejemplos de Uso

#### Crear un libro
```bash
curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{"title": "El Quijote", "author": "Miguel de Cervantes"}'
```

#### Obtener todos los libros
```bash
curl http://localhost:8080/books
```

#### Obtener libro por ID
```bash
curl http://localhost:8080/books/1
```

## 🚦 Cómo ejecutar el proyecto

```bash
# Clonar el repositorio
git clone <repository-url>
cd Api-Rest-books

# Descargar dependencias
go mod tidy

# Ejecutar la aplicación
go run main.go

# La API estará disponible en http://localhost:8080
```

Al ejecutar, verás en consola:
```
Server is running on port 8080
API Endpoints:
GET    /books         - Get all books
POST   /books         - Create a new book  
GET    /books/{id}    - Get a book by ID
PUT    /books/{id}    - Update a book by ID
DELETE /books/{id}    - Delete a book by ID
```

## 🧪 Testing

```bash
# Ejecutar todos los tests (cuando se implementen)
go test ./...

# Ejecutar tests con coverage
go test -cover ./...
```

## 📝 Detalles de Implementación

### Validaciones Implementadas

- **Título y Autor**: No pueden estar vacíos al crear o actualizar un libro
- **ID válido**: Se valida que el ID sea un número entero válido en las rutas

### Manejo de Errores

- **Error de parsing de ID**: Retorna HTTP 400 Bad Request
- **Libro no encontrado**: Retorna HTTP 404 Not Found  
- **Validaciones de negocio**: Retorna HTTP 400 Bad Request
- **Errores de base de datos**: Retorna HTTP 500 Internal Server Error

### Repository Interface

```go
type Store interface {
    GetAll() ([]*model.Book, error)
    GetByID(id int) (*model.Book, error)
    Create(book *model.Book) (*model.Book, error)
    Update(id int, book *model.Book) (*model.Book, error)
    Delete(id int) error
}
```

## 🚧 Mejoras Futuras

- [ ] Implementar tests unitarios para cada capa
- [ ] Agregar middleware de logging
- [ ] Implementar validación más robusta (ISBN, fechas)
- [ ] Agregar paginación en GET /books
- [ ] Implementar autenticación JWT
- [ ] Migrar a PostgreSQL con variables de entorno
- [ ] Agregar documentación con Swagger
- [ ] Implementar graceful shutdown
- [ ] Agregar métricas y monitoring

## 🤝 Contribuciones

Este es un proyecto de aprendizaje. Si encontrás algún error o tenés sugerencias de mejora, no dudes en abrir un issue o enviar un pull request.

---

**¡Happy Coding! 🚀**
