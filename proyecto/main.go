package main

import (
	"log"
	"os"

	"sistema_libros_electronicos/db"
	"sistema_libros_electronicos/handlers"
	"sistema_libros_electronicos/models"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	if err := db.Migrate(); err != nil {
		log.Fatalf("Error al ejecutar migraciones: %v", err)
	}
	if err := models.SeedAdminUser(); err != nil {
		log.Fatalf("Error al crear administrador inicial: %v", err)
	}
	if err := models.SeedCategorias(); err != nil {
		log.Printf("No se pudieron crear categorías iniciales: %v", err)
	}
	if err := models.SeedLibros(); err != nil {
		log.Printf("No se pudieron crear libros iniciales: %v", err)
	}

	router := gin.Default()
	router.LoadHTMLFiles("templates/base.html")
	router.Static("/static", "./static")

	router.GET("/", func(c *gin.Context) { c.Redirect(302, "/login") })

	router.GET("/login", handlers.RenderPage("Iniciar sesión", "templates/pages/login/login.html", "/static/pages/login/login.css", "/static/pages/login/login.js"))
	router.GET("/registro", handlers.RenderPage("Registro de usuario", "templates/pages/register/register.html", "/static/pages/register/register.css", "/static/pages/register/register.js"))
	router.GET("/dashboard", handlers.RenderPage("Panel principal", "templates/pages/dashboard/dashboard.html", "/static/pages/dashboard/dashboard.css", "/static/pages/dashboard/dashboard.js"))
	router.GET("/usuarios", handlers.RenderPage("Administración de usuarios", "templates/pages/usuarios/usuarios.html", "/static/pages/usuarios/usuarios.css", "/static/pages/usuarios/usuarios.js"))
	router.GET("/categorias", handlers.RenderPage("Gestión de categorías", "templates/pages/categorias/categorias.html", "/static/pages/categorias/categorias.css", "/static/pages/categorias/categorias.js"))
	router.GET("/libros", handlers.RenderPage("Libros electrónicos", "templates/pages/libros/libros.html", "/static/pages/libros/libros.css", "/static/pages/libros/libros.js"))
	router.GET("/prestamos", handlers.RenderPage("Préstamos virtuales", "templates/pages/prestamos/prestamos.html", "/static/pages/prestamos/prestamos.css", "/static/pages/prestamos/prestamos.js"))
	router.GET("/mis-prestamos", handlers.RenderPage("Mis préstamos", "templates/pages/mis_prestamos/mis_prestamos.html", "/static/pages/mis_prestamos/mis_prestamos.css", "/static/pages/mis_prestamos/mis_prestamos.js"))
	router.GET("/solicitar-prestamo", handlers.RenderPage("Solicitar préstamo", "templates/pages/solicitar_prestamo/solicitar_prestamo.html", "/static/pages/solicitar_prestamo/solicitar_prestamo.css", "/static/pages/solicitar_prestamo/solicitar_prestamo.js"))
	router.GET("/proyecto", handlers.RenderPage("Proyecto final", "templates/pages/proyecto/proyecto.html", "/static/pages/proyecto/proyecto.css", "/static/pages/proyecto/proyecto.js"))

	api := router.Group("/api")
	{
		api.POST("/auth/register", handlers.Register)
		api.POST("/auth/login", handlers.Login)

		auth := api.Group("")
		auth.Use(handlers.AuthMiddleware())
		{
			auth.GET("/auth/profile", handlers.Profile)
			auth.GET("/dashboard", handlers.GetDashboard)
			auth.GET("/servicios", handlers.GetApiServices)

			auth.GET("/categorias", handlers.GetCategorias)
			auth.GET("/categorias/:id", handlers.GetCategoria)

			auth.GET("/libros", handlers.GetLibros)
			auth.GET("/libros/:id", handlers.GetLibro)

			auth.GET("/prestamos", handlers.GetPrestamos)
			auth.GET("/mis-prestamos", handlers.GetMisPrestamos)
			auth.GET("/prestamos/:id", handlers.GetPrestamo)
			auth.POST("/prestamos/solicitar", handlers.SolicitarPrestamo)
			auth.GET("/prestamos/:id/leer", handlers.ReadPrestamoLibro)
			auth.GET("/prestamos/:id/pdf", handlers.StreamPrestamoPDF)
		}

		admin := api.Group("")
		admin.Use(handlers.AdminMiddleware())
		{
			admin.GET("/usuarios", handlers.GetUsuarios)
			admin.GET("/usuarios/:id", handlers.GetUsuario)
			admin.POST("/usuarios", handlers.CreateUsuario)
			admin.PUT("/usuarios/:id", handlers.UpdateUsuario)
			admin.PATCH("/usuarios/:id/password", handlers.UpdatePasswordUsuario)
			admin.DELETE("/usuarios/:id", handlers.DeleteUsuario)

			admin.POST("/categorias", handlers.CreateCategoria)
			admin.PUT("/categorias/:id", handlers.UpdateCategoria)
			admin.DELETE("/categorias/:id", handlers.DeleteCategoria)

			admin.POST("/libros", handlers.CreateLibro)
			admin.PUT("/libros/:id", handlers.UpdateLibro)
			admin.GET("/libros/:id/pdf", handlers.StreamLibroPDF)
			admin.DELETE("/libros/:id", handlers.DeleteLibro)

			admin.POST("/prestamos", handlers.CreatePrestamo)
			admin.PATCH("/prestamos/:id/aprobar", handlers.ApprovePrestamo)
			admin.PATCH("/prestamos/:id/rechazar", handlers.RejectPrestamo)
			admin.PATCH("/prestamos/:id/devolver", handlers.ReturnPrestamo)
			admin.DELETE("/prestamos/:id", handlers.DeletePrestamo)
		}
	}

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Servidor iniciado en http://localhost:%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
