package handlers

import (
	"net/http"

	"sistema_libros_electronicos/models"

	"github.com/gin-gonic/gin"
)

func GetCategorias(c *gin.Context) {
	categorias, err := models.GetAllCategorias()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"categorias": categorias})
}

func GetCategoria(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	categoria, err := models.GetCategoriaByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "categoría no encontrada"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"categoria": categoria})
}

func CreateCategoria(c *gin.Context) {
	var categoria models.Categoria
	if err := c.ShouldBindJSON(&categoria); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos"})
		return
	}
	categoriaCreada, err := models.CrearCategoria(categoria)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "categoría creada correctamente", "categoria": categoriaCreada})
}

func UpdateCategoria(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var categoria models.Categoria
	if err := c.ShouldBindJSON(&categoria); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos"})
		return
	}
	categoriaActualizada, err := models.ActualizarCategoria(id, categoria)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "categoría actualizada correctamente", "categoria": categoriaActualizada})
}

func DeleteCategoria(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := models.EliminarCategoria(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "categoría desactivada correctamente"})
}
