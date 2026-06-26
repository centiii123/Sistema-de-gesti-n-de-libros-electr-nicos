package handlers

import (
	"net/http"

	"sistema_libros_electronicos/models"

	"github.com/gin-gonic/gin"
)

func GetDashboard(c *gin.Context) {
	claims := claimsContext(c)
	stats, err := models.GetDashboardStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var prestamos []models.Prestamo
	if claims.Rol == "admin" {
		prestamos, _ = models.GetAllPrestamos()
	} else {
		prestamos, _ = models.GetPrestamosByUsuario(claims.ID)
	}
	if len(prestamos) > 5 {
		prestamos = prestamos[:5]
	}
	c.JSON(http.StatusOK, gin.H{"stats": stats, "ultimos_prestamos": prestamos, "rol": claims.Rol})
}

func GetApiServices(c *gin.Context) {
	servicios := []gin.H{
		{"metodo": "POST", "ruta": "/api/auth/register", "modulo": "Autenticación", "descripcion": "Registra un nuevo usuario lector.", "autenticacion": false, "rol": "Público", "body": gin.H{"nombre": "Usuario Demo", "email": "usuario.demo@email.com", "password": "123456"}},
		{"metodo": "POST", "ruta": "/api/auth/login", "modulo": "Autenticación", "descripcion": "Inicia sesión y devuelve token.", "autenticacion": false, "rol": "Público", "body": gin.H{"email": "admin@biblioteca.com", "password": "admin123"}},
		{"metodo": "GET", "ruta": "/api/auth/profile", "modulo": "Autenticación", "descripcion": "Consulta datos del usuario autenticado.", "autenticacion": true, "rol": "Usuario autenticado", "body": nil},
		{"metodo": "GET", "ruta": "/api/dashboard", "modulo": "Dashboard", "descripcion": "Obtiene estadísticas y últimos préstamos.", "autenticacion": true, "rol": "Usuario autenticado", "body": nil},
		{"metodo": "GET", "ruta": "/api/servicios", "modulo": "Servicios REST", "descripcion": "Lista servicios web disponibles en JSON.", "autenticacion": true, "rol": "Usuario autenticado", "body": nil},
		{"metodo": "GET", "ruta": "/api/usuarios", "modulo": "Usuarios", "descripcion": "Lista usuarios registrados.", "autenticacion": true, "rol": "Administrador", "body": nil},
		{"metodo": "GET", "ruta": "/api/usuarios/:id", "modulo": "Usuarios", "descripcion": "Consulta usuario por ID.", "autenticacion": true, "rol": "Administrador", "body": nil},
		{"metodo": "POST", "ruta": "/api/usuarios", "modulo": "Usuarios", "descripcion": "Crea usuario desde administración.", "autenticacion": true, "rol": "Administrador", "body": gin.H{"nombre": "Usuario", "email": "usuario@email.com", "password": "123456", "rol": "usuario", "activo": true}},
		{"metodo": "PUT", "ruta": "/api/usuarios/:id", "modulo": "Usuarios", "descripcion": "Actualiza usuario.", "autenticacion": true, "rol": "Administrador", "body": gin.H{"nombre": "Usuario", "email": "usuario@email.com", "rol": "usuario", "activo": true}},
		{"metodo": "PATCH", "ruta": "/api/usuarios/:id/password", "modulo": "Usuarios", "descripcion": "Cambia contraseña de usuario.", "autenticacion": true, "rol": "Administrador", "body": gin.H{"password": "654321"}},
		{"metodo": "DELETE", "ruta": "/api/usuarios/:id", "modulo": "Usuarios", "descripcion": "Desactiva usuario.", "autenticacion": true, "rol": "Administrador", "body": nil},
		{"metodo": "GET", "ruta": "/api/categorias", "modulo": "Categorías", "descripcion": "Lista categorías.", "autenticacion": true, "rol": "Usuario autenticado", "body": nil},
		{"metodo": "GET", "ruta": "/api/categorias/:id", "modulo": "Categorías", "descripcion": "Consulta categoría por ID.", "autenticacion": true, "rol": "Usuario autenticado", "body": nil},
		{"metodo": "POST", "ruta": "/api/categorias", "modulo": "Categorías", "descripcion": "Crea categoría.", "autenticacion": true, "rol": "Administrador", "body": gin.H{"nombre": "Programación", "descripcion": "Libros técnicos", "activo": true}},
		{"metodo": "PUT", "ruta": "/api/categorias/:id", "modulo": "Categorías", "descripcion": "Actualiza categoría.", "autenticacion": true, "rol": "Administrador", "body": gin.H{"nombre": "Programación", "descripcion": "Libros técnicos", "activo": true}},
		{"metodo": "DELETE", "ruta": "/api/categorias/:id", "modulo": "Categorías", "descripcion": "Desactiva categoría.", "autenticacion": true, "rol": "Administrador", "body": nil},
		{"metodo": "GET", "ruta": "/api/libros", "modulo": "Libros electrónicos", "descripcion": "Lista libros electrónicos.", "autenticacion": true, "rol": "Usuario autenticado", "body": nil},
		{"metodo": "GET", "ruta": "/api/libros/:id", "modulo": "Libros electrónicos", "descripcion": "Consulta libro por ID.", "autenticacion": true, "rol": "Usuario autenticado", "body": nil},
		{"metodo": "POST", "ruta": "/api/libros", "modulo": "Libros electrónicos", "descripcion": "Crea libro subiendo un archivo PDF con multipart/form-data.", "autenticacion": true, "rol": "Administrador", "body": gin.H{"titulo": "Introducción a Go", "autor": "Equipo Académico", "descripcion": "Libro electrónico", "archivo_pdf": "archivo .pdf", "portada_url": "", "id_categoria": 1, "activo": true}},
		{"metodo": "PUT", "ruta": "/api/libros/:id", "modulo": "Libros electrónicos", "descripcion": "Actualiza libro y permite reemplazar el PDF opcionalmente.", "autenticacion": true, "rol": "Administrador", "body": gin.H{"titulo": "Go actualizado", "autor": "Equipo Académico", "descripcion": "Edición actualizada", "archivo_pdf": "archivo .pdf opcional", "portada_url": "", "id_categoria": 1, "activo": true}},
		{"metodo": "GET", "ruta": "/api/libros/:id/pdf", "modulo": "Libros electrónicos", "descripcion": "Muestra vista previa del PDF guardado en el proyecto.", "autenticacion": true, "rol": "Administrador", "body": nil},
		{"metodo": "DELETE", "ruta": "/api/libros/:id", "modulo": "Libros electrónicos", "descripcion": "Desactiva libro.", "autenticacion": true, "rol": "Administrador", "body": nil},
		{"metodo": "GET", "ruta": "/api/prestamos", "modulo": "Préstamos", "descripcion": "Admin ve todos los préstamos; usuario ve los suyos.", "autenticacion": true, "rol": "Usuario autenticado", "body": nil},
		{"metodo": "GET", "ruta": "/api/mis-prestamos", "modulo": "Mis préstamos", "descripcion": "Lista préstamos del usuario autenticado.", "autenticacion": true, "rol": "Usuario", "body": nil},
		{"metodo": "GET", "ruta": "/api/prestamos/:id", "modulo": "Préstamos", "descripcion": "Consulta préstamo por ID.", "autenticacion": true, "rol": "Usuario autenticado", "body": nil},
		{"metodo": "POST", "ruta": "/api/prestamos/solicitar", "modulo": "Solicitud de préstamo", "descripcion": "Solicita préstamo de un libro desde el rol usuario.", "autenticacion": true, "rol": "Usuario", "body": gin.H{"id_libro": 1}},
		{"metodo": "GET", "ruta": "/api/prestamos/:id/leer", "modulo": "Lectura", "descripcion": "Devuelve datos del libro si el préstamo fue aprobado.", "autenticacion": true, "rol": "Usuario", "body": nil},
		{"metodo": "GET", "ruta": "/api/prestamos/:id/pdf", "modulo": "Lectura", "descripcion": "Entrega el PDF del libro aprobado para mostrarlo en modal.", "autenticacion": true, "rol": "Usuario", "body": nil},
		{"metodo": "POST", "ruta": "/api/prestamos", "modulo": "Préstamos", "descripcion": "Crea un préstamo aprobado directamente por admin.", "autenticacion": true, "rol": "Administrador", "body": gin.H{"id_usuario": 1, "id_libro": 1}},
		{"metodo": "PATCH", "ruta": "/api/prestamos/:id/aprobar", "modulo": "Préstamos", "descripcion": "Aprueba solicitud de préstamo y habilita lectura.", "autenticacion": true, "rol": "Administrador", "body": nil},
		{"metodo": "PATCH", "ruta": "/api/prestamos/:id/rechazar", "modulo": "Préstamos", "descripcion": "Rechaza solicitud de préstamo.", "autenticacion": true, "rol": "Administrador", "body": gin.H{"observacion": "Motivo del rechazo"}},
		{"metodo": "PATCH", "ruta": "/api/prestamos/:id/devolver", "modulo": "Préstamos", "descripcion": "Registra devolución.", "autenticacion": true, "rol": "Administrador", "body": nil},
		{"metodo": "DELETE", "ruta": "/api/prestamos/:id", "modulo": "Préstamos", "descripcion": "Elimina préstamo del historial.", "autenticacion": true, "rol": "Administrador", "body": nil},
	}

	c.JSON(http.StatusOK, gin.H{
		"total":      len(servicios),
		"formato":    "JSON",
		"tecnologia": "Go + Gin Gonic + PostgreSQL + JavaScript Async/Await",
		"servicios":  servicios,
	})
}
