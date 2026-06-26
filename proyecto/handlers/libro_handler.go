package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"sistema_libros_electronicos/models"

	"github.com/gin-gonic/gin"
)

const librosUploadDir = "uploads/libros"

func GetLibros(c *gin.Context) {
	libros, err := models.GetAllLibros()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	claims := claimsContext(c)
	if claims.Rol != "admin" {
		for i := range libros {
			libros[i].Contenido = ""
			libros[i].ArchivoURL = ""
		}
	}
	c.JSON(http.StatusOK, gin.H{"libros": libros})
}

func GetLibro(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	libro, err := models.GetLibroByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "libro no encontrado"})
		return
	}
	claims := claimsContext(c)
	if claims.Rol != "admin" {
		libro.Contenido = ""
		libro.ArchivoURL = ""
	}
	c.JSON(http.StatusOK, gin.H{"libro": libro})
}

func CreateLibro(c *gin.Context) {
	libro, err := libroFromMultipart(c, models.Libro{}, true)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	libroCreado, err := models.CrearLibro(libro)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "libro creado correctamente", "libro": libroCreado})
}

func UpdateLibro(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	existente, err := models.GetLibroByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "libro no encontrado"})
		return
	}

	libro, err := libroFromMultipart(c, existente, false)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	libroActualizado, err := models.ActualizarLibro(id, libro)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "libro actualizado correctamente", "libro": libroActualizado})
}

func DeleteLibro(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := models.EliminarLibro(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "libro desactivado correctamente"})
}

func StreamLibroPDF(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	libro, err := models.GetLibroByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "libro no encontrado"})
		return
	}
	streamPDF(c, libro.ArchivoURL, libro.Titulo)
}

func libroFromMultipart(c *gin.Context, actual models.Libro, requirePDF bool) (models.Libro, error) {
	if err := c.Request.ParseMultipartForm(50 << 20); err != nil {
		return models.Libro{}, fmt.Errorf("datos inválidos o archivo demasiado grande")
	}

	libro := actual
	libro.Titulo = strings.TrimSpace(c.PostForm("titulo"))
	libro.Autor = strings.TrimSpace(c.PostForm("autor"))
	libro.Descripcion = strings.TrimSpace(c.PostForm("descripcion"))
	libro.PortadaURL = strings.TrimSpace(c.PostForm("portada_url"))
	libro.Contenido = strings.TrimSpace(c.PostForm("contenido"))
	libro.CategoriaID = parsePostInt(c, "id_categoria")
	libro.Activo = parsePostBool(c, "activo", true)

	file, err := c.FormFile("archivo_pdf")
	if err != nil {
		if requirePDF || !actual.TienePDF {
			return models.Libro{}, fmt.Errorf("debes subir el libro en formato PDF")
		}
		return libro, nil
	}

	ruta, err := savePDFUpload(c, file.Filename)
	if err != nil {
		return models.Libro{}, err
	}
	libro.ArchivoURL = ruta
	return libro, nil
}

func savePDFUpload(c *gin.Context, originalName string) (string, error) {
	fileHeader, err := c.FormFile("archivo_pdf")
	if err != nil {
		return "", fmt.Errorf("no se recibió el archivo PDF")
	}

	if fileHeader.Size <= 0 {
		return "", fmt.Errorf("el archivo PDF está vacío")
	}
	if fileHeader.Size > 25*1024*1024 {
		return "", fmt.Errorf("el PDF no debe superar los 25 MB")
	}

	ext := strings.ToLower(filepath.Ext(originalName))
	if ext != ".pdf" {
		return "", fmt.Errorf("solo se permiten archivos PDF")
	}

	opened, err := fileHeader.Open()
	if err != nil {
		return "", fmt.Errorf("no se pudo leer el PDF")
	}
	defer opened.Close()

	header := make([]byte, 4)
	if _, err := opened.Read(header); err != nil || string(header) != "%PDF" {
		return "", fmt.Errorf("el archivo seleccionado no parece ser un PDF válido")
	}

	if err := os.MkdirAll(librosUploadDir, 0755); err != nil {
		return "", fmt.Errorf("no se pudo crear la carpeta de libros")
	}

	base := strings.TrimSuffix(filepath.Base(originalName), filepath.Ext(originalName))
	base = sanitizeFilename(base)
	if base == "" {
		base = "libro"
	}
	filename := fmt.Sprintf("%d_%s.pdf", time.Now().UnixNano(), base)
	destino := filepath.Join(librosUploadDir, filename)

	if err := c.SaveUploadedFile(fileHeader, destino); err != nil {
		return "", fmt.Errorf("no se pudo guardar el PDF en el proyecto")
	}

	return filepath.ToSlash(destino), nil
}

func streamPDF(c *gin.Context, path string, title string) {
	cleanPath := filepath.Clean(path)
	if cleanPath == "." || cleanPath == "" || !strings.HasPrefix(filepath.ToSlash(cleanPath), "uploads/libros/") {
		c.JSON(http.StatusNotFound, gin.H{"error": "este libro no tiene un PDF cargado"})
		return
	}
	if _, err := os.Stat(cleanPath); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no se encontró el PDF guardado en el proyecto"})
		return
	}
	filename := sanitizeFilename(title)
	if filename == "" {
		filename = "libro"
	}
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf("inline; filename=\"%s.pdf\"", filename))
	c.File(cleanPath)
}

func sanitizeFilename(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	name = strings.ReplaceAll(name, " ", "_")
	re := regexp.MustCompile(`[^a-z0-9_\-]`)
	name = re.ReplaceAllString(name, "")
	return strings.Trim(name, "_")
}

func parsePostInt(c *gin.Context, key string) int {
	value := strings.TrimSpace(c.PostForm(key))
	if value == "" {
		return 0
	}
	number, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return number
}

func parsePostBool(c *gin.Context, key string, defaultValue bool) bool {
	value := strings.ToLower(strings.TrimSpace(c.PostForm(key)))
	if value == "" {
		return defaultValue
	}
	return value == "true" || value == "1" || value == "on" || value == "si" || value == "sí"
}
