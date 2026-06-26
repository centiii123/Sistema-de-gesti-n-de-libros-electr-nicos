# Servicios REST JSON

El sistema expone servicios REST en formato JSON para comunicar el frontend con el backend.

Estos servicios permiten:

- Registrar e iniciar sesión de usuarios.
- Consultar el perfil autenticado.
- Administrar usuarios, categorías, libros electrónicos y préstamos.
- Solicitar préstamos desde el rol usuario.
- Aprobar o rechazar solicitudes desde el rol administrador.
- Leer el PDF de un libro únicamente cuando el préstamo fue aprobado.
- Registrar devoluciones.
- Consultar estadísticas del panel principal.
- Intercambiar datos en formato JSON usando JavaScript con `async/await`.

Todos los servicios protegidos usan el encabezado:

```txt
Authorization: Bearer <token>
```

## Endpoints principales

| Método | Ruta | Módulo | Acceso |
|---|---|---|---|
| POST | `/api/auth/register` | Autenticación | Público |
| POST | `/api/auth/login` | Autenticación | Público |
| GET | `/api/auth/profile` | Autenticación | Usuario autenticado |
| GET | `/api/dashboard` | Dashboard | Usuario autenticado |
| GET | `/api/servicios` | Servicios REST | Usuario autenticado |
| GET | `/api/usuarios` | Usuarios | Administrador |
| GET | `/api/usuarios/:id` | Usuarios | Administrador |
| POST | `/api/usuarios` | Usuarios | Administrador |
| PUT | `/api/usuarios/:id` | Usuarios | Administrador |
| PATCH | `/api/usuarios/:id/password` | Usuarios | Administrador |
| DELETE | `/api/usuarios/:id` | Usuarios | Administrador |
| GET | `/api/categorias` | Categorías | Usuario autenticado |
| GET | `/api/categorias/:id` | Categorías | Usuario autenticado |
| POST | `/api/categorias` | Categorías | Administrador |
| PUT | `/api/categorias/:id` | Categorías | Administrador |
| DELETE | `/api/categorias/:id` | Categorías | Administrador |
| GET | `/api/libros` | Libros electrónicos | Usuario autenticado |
| GET | `/api/libros/:id` | Libros electrónicos | Usuario autenticado |
| POST | `/api/libros` | Libros electrónicos con PDF multipart/form-data | Administrador |
| PUT | `/api/libros/:id` | Reemplazo opcional de PDF | Administrador |
| GET | `/api/libros/:id/pdf` | Vista previa PDF | Administrador |
| DELETE | `/api/libros/:id` | Libros electrónicos | Administrador |
| GET | `/api/prestamos` | Préstamos | Usuario autenticado |
| GET | `/api/mis-prestamos` | Mis préstamos | Usuario autenticado |
| GET | `/api/prestamos/:id` | Préstamos | Usuario autenticado |
| POST | `/api/prestamos/solicitar` | Solicitud de préstamo | Usuario |
| GET | `/api/prestamos/:id/leer` | Datos del libro aprobado | Usuario con préstamo aprobado |
| GET | `/api/prestamos/:id/pdf` | Lectura PDF protegida | Usuario con préstamo aprobado |
| POST | `/api/prestamos` | Préstamos | Administrador |
| PATCH | `/api/prestamos/:id/aprobar` | Préstamos | Administrador |
| PATCH | `/api/prestamos/:id/rechazar` | Préstamos | Administrador |
| PATCH | `/api/prestamos/:id/devolver` | Préstamos | Administrador |
| DELETE | `/api/prestamos/:id` | Préstamos | Administrador |

## Ejemplo de login

```http
POST /api/auth/login
Content-Type: application/json

{
  "email": "admin@biblioteca.com",
  "password": "admin123"
}
```

## Ejemplo de creación de libro con PDF

```http
POST /api/libros
Authorization: Bearer <token-admin>
Content-Type: multipart/form-data

titulo=Introducción a Go
autor=Equipo Académico
descripcion=Libro electrónico sobre Golang y servicios web
id_categoria=1
activo=true
archivo_pdf=<archivo .pdf>
```

El archivo se guarda dentro del proyecto en `uploads/libros/`. No se usa URL externa para el PDF.

## Ejemplo de solicitud de préstamo del usuario

```http
POST /api/prestamos/solicitar
Content-Type: application/json
Authorization: Bearer <token>

{
  "id_libro": 1
}
```

## Ejemplo de aprobación de préstamo

```http
PATCH /api/prestamos/1/aprobar
Authorization: Bearer <token-admin>
```

## Ejemplo de lectura del PDF aprobado

```http
GET /api/prestamos/1/pdf
Authorization: Bearer <token-usuario>
```

El frontend obtiene el PDF con `async/await`, crea un `Blob` temporal y lo muestra dentro de un modal.
