package handlers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"sistema_libros_electronicos/models"

	"github.com/gin-gonic/gin"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type PasswordRequest struct {
	Password string `json:"password"`
}

type AuthClaims struct {
	ID         int
	Email      string
	Rol        string
	Expiracion int64
}

func getSecret() []byte {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "secreto_desarrollo"
	}
	return []byte(secret)
}

func firmar(payload string) string {
	mac := hmac.New(sha256.New, getSecret())
	mac.Write([]byte(payload))
	firma := mac.Sum(nil)
	return base64.RawURLEncoding.EncodeToString(firma)
}

func GenerarToken(usuario models.Usuario) string {
	expiracion := time.Now().Add(24 * time.Hour).Unix()
	payload := fmt.Sprintf("%d|%s|%s|%d", usuario.ID, usuario.Email, usuario.Rol, expiracion)
	payloadBase64 := base64.RawURLEncoding.EncodeToString([]byte(payload))
	return payloadBase64 + "." + firmar(payload)
}

func ValidarToken(token string) (AuthClaims, error) {
	partes := strings.Split(token, ".")
	if len(partes) != 2 {
		return AuthClaims{}, errors.New("token inválido")
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(partes[0])
	if err != nil {
		return AuthClaims{}, errors.New("token inválido")
	}

	payload := string(payloadBytes)
	firmaEsperada := firmar(payload)
	if !hmac.Equal([]byte(firmaEsperada), []byte(partes[1])) {
		return AuthClaims{}, errors.New("token inválido")
	}

	campos := strings.Split(payload, "|")
	if len(campos) != 4 {
		return AuthClaims{}, errors.New("token inválido")
	}

	id, err := strconv.Atoi(campos[0])
	if err != nil {
		return AuthClaims{}, errors.New("token inválido")
	}

	expiracion, err := strconv.ParseInt(campos[3], 10, 64)
	if err != nil {
		return AuthClaims{}, errors.New("token inválido")
	}

	if time.Now().Unix() > expiracion {
		return AuthClaims{}, errors.New("token expirado")
	}

	return AuthClaims{ID: id, Email: campos[1], Rol: campos[2], Expiracion: expiracion}, nil
}

func obtenerClaimsDesdeHeader(c *gin.Context) (AuthClaims, error) {
	header := c.GetHeader("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		return AuthClaims{}, errors.New("token requerido")
	}

	token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	return ValidarToken(token)
}

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, err := obtenerClaimsDesdeHeader(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			c.Abort()
			return
		}
		c.Set("auth", claims)
		c.Next()
	}
}

func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, err := obtenerClaimsDesdeHeader(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			c.Abort()
			return
		}
		if claims.Rol != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "solo el administrador puede realizar esta acción"})
			c.Abort()
			return
		}
		c.Set("auth", claims)
		c.Next()
	}
}

func Register(c *gin.Context) {
	var usuario models.Usuario
	if err := c.ShouldBindJSON(&usuario); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos"})
		return
	}

	usuario.Rol = "usuario"
	usuarioCreado, err := models.CrearUsuario(usuario)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "usuario registrado correctamente", "usuario": usuarioCreado, "token": GenerarToken(usuarioCreado)})
}

func Login(c *gin.Context) {
	var datos LoginRequest
	if err := c.ShouldBindJSON(&datos); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos"})
		return
	}

	usuario, err := models.LoginUsuario(datos.Email, datos.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "login correcto", "usuario": usuario, "token": GenerarToken(usuario)})
}

func Profile(c *gin.Context) {
	claims, err := obtenerClaimsDesdeHeader(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	usuario, err := models.GetUsuarioByID(claims.ID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "usuario no encontrado"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"usuario": usuario})
}
