package handlers

import (
	"net/http"

	"sistema_libros_electronicos/models"

	"github.com/gin-gonic/gin"
)

func GetUsuarios(c *gin.Context) {
	usuarios, err := models.GetAllUsuarios()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"usuarios": usuarios})
}

func GetUsuario(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	usuario, err := models.GetUsuarioByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "usuario no encontrado"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"usuario": usuario})
}

func CreateUsuario(c *gin.Context) {
	var usuario models.Usuario
	if err := c.ShouldBindJSON(&usuario); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos"})
		return
	}
	usuarioCreado, err := models.CrearUsuario(usuario)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "usuario creado correctamente", "usuario": usuarioCreado})
}

func UpdateUsuario(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var usuario models.Usuario
	if err := c.ShouldBindJSON(&usuario); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos"})
		return
	}
	usuarioActualizado, err := models.ActualizarUsuario(id, usuario)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "usuario actualizado correctamente", "usuario": usuarioActualizado})
}

func UpdatePasswordUsuario(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var datos PasswordRequest
	if err := c.ShouldBindJSON(&datos); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos"})
		return
	}
	if err := models.CambiarPasswordUsuario(id, datos.Password); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "contraseña actualizada correctamente"})
}

func DeleteUsuario(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := models.EliminarUsuario(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "usuario desactivado correctamente"})
}
