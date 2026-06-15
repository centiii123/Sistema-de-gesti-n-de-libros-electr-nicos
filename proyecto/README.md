# Sistema de Gestión de Libros Electrónicos - Go + PostgreSQL

Proyecto académico desarrollado con arquitectura similar a MVC:

- `db`: conexión y migraciones de PostgreSQL.
- `models`: lógica de datos con structs y consultas SQL.
- `handlers`: controladores API REST y renderizado de páginas.
- `templates`: vistas HTML modulares.
- `static`: CSS y JavaScript separado por módulo.

## Ajustes visuales incluidos

- Sidebar oscuro estilo dashboard moderno.
- Botón para contraer/expandir el menú lateral.
- Vista compacta solo con íconos.
- Diseño responsive para pantallas pequeñas.
- Implementación de Bootstrap 5.
- Uso de Bootstrap Icons.
- Frontend modular: cada pantalla mantiene su propio `html`, `css` y `js`.
- Consumo de API REST con `async/await` desde JavaScript.

## Instalación rápida

1. Crea la base de datos en PostgreSQL:

```sql
CREATE DATABASE biblioteca_electronica;
```

2. Copia `.env.example` como `.env` y ajusta usuario/clave de PostgreSQL.

3. Instala dependencias y ejecuta:

```bash
go mod tidy
go run main.go
```

4. Abre:

```txt
http://localhost:8080
```

## Usuario administrador inicial

Se crea automáticamente si no existe ningún usuario con rol `admin`.

- Email: `admin@biblioteca.com`
- Password: `admin123`

Puedes cambiar esos datos en el archivo `.env`.
