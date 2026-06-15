package handlers

import (
	"net/http"
	"strconv"

	"sistema_libros_electronicos/models"

	"github.com/gin-gonic/gin"
)

type UsuarioForm struct {
	Nombre   string `json:"nombre"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Rol      string `json:"rol"`
	Activo   *bool  `json:"activo"`
}

type PasswordForm struct {
	Password string `json:"password"`
}

func GetUsuarios(c *gin.Context) {
	usuarios, err := models.GetAllUsuarios()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, usuarios)
}

func GetUsuario(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}

	usuario, err := models.GetUsuarioByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "usuario no encontrado"})
		return
	}

	c.JSON(http.StatusOK, usuario)
}

func CreateUsuario(c *gin.Context) {
	var form UsuarioForm
	if err := c.ShouldBindJSON(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos"})
		return
	}

	usuario := models.Usuario{
		Nombre:   form.Nombre,
		Email:    form.Email,
		Password: form.Password,
		Rol:      form.Rol,
	}

	usuarioCreado, err := models.CrearUsuario(usuario)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if form.Activo != nil && !*form.Activo {
		usuarioCreado.Activo = false
		usuarioCreado, _ = models.ActualizarUsuario(usuarioCreado.ID, usuarioCreado)
	}

	c.JSON(http.StatusCreated, usuarioCreado)
}

func UpdateUsuario(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}

	var form UsuarioForm
	if err := c.ShouldBindJSON(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos"})
		return
	}

	activo := true
	if form.Activo != nil {
		activo = *form.Activo
	}

	usuario := models.Usuario{
		Nombre: form.Nombre,
		Email:  form.Email,
		Rol:    form.Rol,
		Activo: activo,
	}

	usuarioActualizado, err := models.ActualizarUsuario(id, usuario)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, usuarioActualizado)
}

func UpdatePasswordUsuario(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}

	var form PasswordForm
	if err := c.ShouldBindJSON(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos"})
		return
	}

	if err := models.ActualizarPasswordUsuario(id, form.Password); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "contraseña actualizada"})
}

func DeleteUsuario(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}

	if err := models.EliminarUsuario(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "usuario eliminado correctamente"})
}
