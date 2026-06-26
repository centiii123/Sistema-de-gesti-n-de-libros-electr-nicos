package handlers

import (
	"net/http"

	"sistema_libros_electronicos/models"

	"github.com/gin-gonic/gin"
)

type SolicitudPrestamoRequest struct {
	LibroID int `json:"id_libro"`
}

func claimsContext(c *gin.Context) AuthClaims {
	value, exists := c.Get("auth")
	if !exists {
		return AuthClaims{}
	}
	claims, ok := value.(AuthClaims)
	if !ok {
		return AuthClaims{}
	}
	return claims
}

func GetPrestamos(c *gin.Context) {
	claims := claimsContext(c)
	var prestamos []models.Prestamo
	var err error

	if claims.Rol == "admin" {
		prestamos, err = models.GetAllPrestamos()
	} else {
		prestamos, err = models.GetPrestamosByUsuario(claims.ID)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"prestamos": prestamos})
}

func GetMisPrestamos(c *gin.Context) {
	claims := claimsContext(c)
	prestamos, err := models.GetPrestamosByUsuario(claims.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"prestamos": prestamos})
}

func GetPrestamo(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	prestamo, err := models.GetPrestamoByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "préstamo no encontrado"})
		return
	}

	claims := claimsContext(c)
	if claims.Rol != "admin" && prestamo.UsuarioID != claims.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": "no puedes consultar préstamos de otro usuario"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"prestamo": prestamo})
}

func CreatePrestamo(c *gin.Context) {
	var prestamo models.Prestamo
	if err := c.ShouldBindJSON(&prestamo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos"})
		return
	}
	prestamoCreado, err := models.CrearPrestamo(prestamo)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "préstamo aprobado y registrado correctamente", "prestamo": prestamoCreado})
}

func SolicitarPrestamo(c *gin.Context) {
	claims := claimsContext(c)
	var request SolicitudPrestamoRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos"})
		return
	}

	prestamo, err := models.SolicitarPrestamo(claims.ID, request.LibroID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "solicitud enviada correctamente. Espera la aprobación del administrador", "prestamo": prestamo})
}

func ApprovePrestamo(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	prestamo, err := models.AprobarPrestamo(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "solicitud aprobada. El usuario ya puede leer el libro", "prestamo": prestamo})
}

func RejectPrestamo(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var request models.PrestamoObservacion
	_ = c.ShouldBindJSON(&request)
	prestamo, err := models.RechazarPrestamo(id, request.Observacion)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "solicitud rechazada correctamente", "prestamo": prestamo})
}

func ReturnPrestamo(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	prestamo, err := models.DevolverPrestamo(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "devolución registrada correctamente", "prestamo": prestamo})
}

func ReadPrestamoLibro(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	claims := claimsContext(c)
	libro, err := models.GetLibroPrestadoParaLectura(claims.ID, id)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	libro.ArchivoURL = ""
	c.JSON(http.StatusOK, gin.H{"libro": libro, "pdf_url": "/api/prestamos/" + c.Param("id") + "/pdf"})
}

func StreamPrestamoPDF(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	claims := claimsContext(c)
	prestamo, err := models.GetPrestamoByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "préstamo no encontrado"})
		return
	}
	if claims.Rol != "admin" && prestamo.UsuarioID != claims.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": "no puedes leer préstamos de otro usuario"})
		return
	}
	if prestamo.Estado != "aprobado" && prestamo.Estado != "prestado" {
		c.JSON(http.StatusForbidden, gin.H{"error": "el préstamo aún no fue aprobado para lectura"})
		return
	}
	libro, err := models.GetLibroByID(prestamo.LibroID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "libro no encontrado"})
		return
	}
	streamPDF(c, libro.ArchivoURL, libro.Titulo)
}

func DeletePrestamo(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := models.EliminarPrestamo(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "préstamo eliminado correctamente"})
}
