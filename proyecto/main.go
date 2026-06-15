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

	router := gin.Default()
	router.LoadHTMLFiles("templates/base.html")
	router.Static("/static", "./static")

	router.GET("/", func(c *gin.Context) {
		c.Redirect(302, "/login")
	})

	router.GET("/login", handlers.RenderPage(
		"Iniciar sesión",
		"templates/pages/login/login.html",
		"/static/pages/login/login.css",
		"/static/pages/login/login.js",
	))

	router.GET("/registro", handlers.RenderPage(
		"Registro de usuario",
		"templates/pages/register/register.html",
		"/static/pages/register/register.css",
		"/static/pages/register/register.js",
	))

	router.GET("/dashboard", handlers.RenderPage(
		"Panel principal",
		"templates/pages/dashboard/dashboard.html",
		"/static/pages/dashboard/dashboard.css",
		"/static/pages/dashboard/dashboard.js",
	))

	router.GET("/usuarios", handlers.RenderPage(
		"Administración de usuarios",
		"templates/pages/usuarios/usuarios.html",
		"/static/pages/usuarios/usuarios.css",
		"/static/pages/usuarios/usuarios.js",
	))

	router.GET("/categorias", handlers.RenderPage(
		"Gestión de categorías",
		"templates/pages/categorias/categorias.html",
		"/static/pages/categorias/categorias.css",
		"/static/pages/categorias/categorias.js",
	))

	api := router.Group("/api")
	{
		api.POST("/auth/register", handlers.Register)
		api.POST("/auth/login", handlers.Login)

		api.GET("/categorias", handlers.GetCategorias)
		api.GET("/categorias/:id", handlers.GetCategoria)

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
