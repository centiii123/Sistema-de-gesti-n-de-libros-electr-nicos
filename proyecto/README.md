# Sistema de Gestión de Libros Electrónicos

## Datos del proyecto

- **Asignatura:** Programación Orientada a Objetos
- **Proyecto:** Sistema de Gestión de Libros Electrónicos
- **Integrante:** Enrique Sebastian Mera Yela
- **Institución:** Universidad Internacional
- **Fecha:** Quito, 24 de mayo de 2026

## Objetivo general

Desarrollar una aplicación web para gestionar libros electrónicos mediante una arquitectura MVC usando Go, PostgreSQL, HTML, CSS, JavaScript, Bootstrap y servicios REST con intercambio de datos en formato JSON.

## Funcionalidades principales

1. Registro de usuarios.
2. Inicio de sesión con token.
3. Roles de usuario y administrador.
4. Administración completa de usuarios.
5. Gestión completa de categorías.
6. Gestión completa de libros electrónicos, subiendo archivos PDF que quedan guardados dentro del proyecto.
7. Solicitud de préstamo desde el rol usuario.
8. Aprobación o rechazo de préstamos desde el rol administrador.
9. Lectura del PDF aprobado dentro de un modal protegido por sesión.
10. Registro de devoluciones.
11. Dashboard con estadísticas y últimos préstamos.
12. Página de proyecto con explicación académica.
13. Sidebar responsive con Bootstrap e íconos.

## Flujo de préstamos implementado

1. El usuario inicia sesión y entra al módulo **Solicitar préstamo**.
2. El usuario selecciona un libro del catálogo y envía la solicitud.
3. La solicitud queda con estado `solicitado`.
4. El administrador entra al módulo **Préstamos** y puede aprobar o rechazar.
5. Si aprueba, el estado cambia a `aprobado` y el usuario puede entrar a **Mis préstamos**.
6. Desde **Mis préstamos**, el usuario pulsa **Leer PDF** y el archivo se abre en un modal.
7. El administrador puede registrar la devolución cuando corresponda. El PDF se guarda físicamente en `uploads/libros/` y no se carga como URL externa.

## Arquitectura

El proyecto usa arquitectura MVC:

```txt
proyecto/
├── db/              # Conexión y migración de PostgreSQL
├── handlers/        # Controladores HTTP y servicios REST
├── models/          # Modelos y lógica de datos
├── templates/       # Vistas HTML modulares
├── static/          # CSS y JS separados por módulo
├── uploads/libros/  # PDFs guardados dentro del proyecto
├── docs/            # Evidencias, guion, servicios REST y explicación del proyecto
├── main.go          # Configuración principal del servidor
├── go.mod           # Dependencias del proyecto
└── docker-compose.yml
```

## Tecnologías utilizadas

| Tecnología | Uso |
|---|---|
| Go | Backend |
| Gin Gonic | API REST y rutas |
| PostgreSQL | Base de datos |
| HTML5 | Estructura visual |
| CSS3 | Estilos personalizados |
| JavaScript | Lógica del frontend |
| Async/Await | Consumo de API REST |
| Bootstrap 5 | Diseño responsive |
| Bootstrap Icons | Íconos del sistema |
| Docker Compose | Base de datos local opcional |

## Servicios REST implementados

El proyecto incluye más de 8 servicios web:

| Método | Ruta | Función |
|---|---|---|
| POST | `/api/auth/register` | Registrar usuario |
| POST | `/api/auth/login` | Iniciar sesión |
| GET | `/api/auth/profile` | Consultar perfil autenticado |
| GET | `/api/dashboard` | Consultar estadísticas |
| GET | `/api/servicios` | Listar servicios del proyecto |
| GET | `/api/usuarios` | Listar usuarios |
| GET | `/api/usuarios/:id` | Consultar usuario por ID |
| POST | `/api/usuarios` | Crear usuario |
| PUT | `/api/usuarios/:id` | Actualizar usuario |
| PATCH | `/api/usuarios/:id/password` | Cambiar contraseña |
| DELETE | `/api/usuarios/:id` | Desactivar usuario |
| GET | `/api/categorias` | Listar categorías |
| GET | `/api/categorias/:id` | Consultar categoría por ID |
| POST | `/api/categorias` | Crear categoría |
| PUT | `/api/categorias/:id` | Actualizar categoría |
| DELETE | `/api/categorias/:id` | Desactivar categoría |
| GET | `/api/libros` | Listar libros |
| GET | `/api/libros/:id` | Consultar libro por ID |
| POST | `/api/libros` | Crear libro con archivo PDF multipart/form-data |
| PUT | `/api/libros/:id` | Actualizar libro y reemplazar PDF opcionalmente |
| DELETE | `/api/libros/:id` | Desactivar libro |
| GET | `/api/prestamos` | Listar préstamos. Admin ve todos; usuario ve los suyos. |
| GET | `/api/mis-prestamos` | Listar préstamos del usuario autenticado |
| GET | `/api/prestamos/:id` | Consultar préstamo por ID |
| POST | `/api/prestamos/solicitar` | Solicitar préstamo desde el rol usuario |
| GET | `/api/prestamos/:id/leer` | Consultar datos del libro si el préstamo está aprobado |
| GET | `/api/prestamos/:id/pdf` | Leer el PDF del préstamo aprobado |
| GET | `/api/libros/:id/pdf` | Vista previa del PDF, solo administrador |
| POST | `/api/prestamos` | Crear préstamo directo desde administrador |
| PATCH | `/api/prestamos/:id/aprobar` | Aprobar solicitud de préstamo |
| PATCH | `/api/prestamos/:id/rechazar` | Rechazar solicitud de préstamo |
| PATCH | `/api/prestamos/:id/devolver` | Registrar devolución |
| DELETE | `/api/prestamos/:id` | Eliminar préstamo |

## Instalación

### 1. Abrir el proyecto

```bash
cd sistema_libros_electronicos_completo/proyecto
```

### 2. Configurar variables de entorno

```bash
cp .env.example .env
```

Edita `.env` si tu usuario o contraseña de PostgreSQL son diferentes.

### 3. Opción recomendada: levantar PostgreSQL con Docker

```bash
docker compose up -d
```

### 4. Instalar dependencias y ejecutar

```bash
go mod tidy
go run main.go
```

### 5. Abrir en el navegador

```txt
http://localhost:8080
```

## Usuario administrador inicial

```txt
Email: admin@biblioteca.com
Password: admin123
```

Este usuario se crea automáticamente al iniciar el proyecto por primera vez.

## Consumo API con Async/Await

El frontend consume la API REST usando `fetch` y `async/await` desde archivos JavaScript separados por módulo. Para los libros se usa `FormData` y `multipart/form-data` para subir PDFs. Ejemplo:

```js
const data = await apiFetch("/libros");
```

## Módulos visuales

- Login
- Registro
- Panel principal
- Usuarios, solo administrador
- Categorías, solo administrador
- Libros electrónicos, solo administrador
- Préstamos, solo administrador
- Solicitar préstamo, solo usuario
- Mis préstamos, solo usuario
- Proyecto

## Conclusión

La aplicación integra los conocimientos de programación orientada a objetos, arquitectura MVC, conexión a base de datos, servicios web, JSON y desarrollo frontend modular. El sistema permite administrar información de forma organizada y demuestra cómo un backend en Go puede comunicarse con una interfaz web moderna mediante una API REST.


## Carga de libros en PDF

El módulo **Libros electrónicos** ya no solicita una URL del archivo. El administrador debe seleccionar un archivo `.pdf` desde el formulario.

- Al crear un libro, el PDF es obligatorio.
- Al editar un libro, el PDF puede dejarse vacío para conservar el archivo actual.
- Los archivos se guardan dentro del proyecto en `uploads/libros/`.
- El usuario no accede directamente a esa carpeta; el PDF se entrega mediante endpoints protegidos con token.
- Cuando el préstamo está aprobado, el módulo **Mis préstamos** abre el PDF dentro de un modal usando un `iframe` y un `Blob` obtenido con `async/await`.
