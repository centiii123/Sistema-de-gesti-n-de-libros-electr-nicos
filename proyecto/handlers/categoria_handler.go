package handlers

import (
	"net/http"
	"strconv"

	"sistema_libros_electronicos/models"

	"github.com/gin-gonic/gin"
)

type CategoriaForm struct {
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
	Activo      *bool  `json:"activo"`
}

func GetCategorias(c *gin.Context) {
	categorias, err := models.GetAllCategorias()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, categorias)
}

func GetCategoria(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}

	categoria, err := models.GetCategoriaByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "categoría no encontrada"})
		return
	}

	c.JSON(http.StatusOK, categoria)
}

func CreateCategoria(c *gin.Context) {
	var form CategoriaForm
	if err := c.ShouldBindJSON(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos"})
		return
	}

	categoria := models.Categoria{
		Nombre:      form.Nombre,
		Descripcion: form.Descripcion,
	}

	categoriaCreada, err := models.CrearCategoria(categoria)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, categoriaCreada)
}

func UpdateCategoria(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}

	var form CategoriaForm
	if err := c.ShouldBindJSON(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos"})
		return
	}

	activo := true
	if form.Activo != nil {
		activo = *form.Activo
	}

	categoria := models.Categoria{
		Nombre:      form.Nombre,
		Descripcion: form.Descripcion,
		Activo:      activo,
	}

	categoriaActualizada, err := models.ActualizarCategoria(id, categoria)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, categoriaActualizada)
}

func DeleteCategoria(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}

	if err := models.EliminarCategoria(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "categoría desactivada correctamente"})
}
