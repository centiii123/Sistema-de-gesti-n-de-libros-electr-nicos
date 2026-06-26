package models

import (
	"database/sql"
	"errors"
	"os"
	"strings"
	"time"

	"sistema_libros_electronicos/db"

	"golang.org/x/crypto/bcrypt"
)

type Usuario struct {
	ID            int       `json:"id"`
	Nombre        string    `json:"nombre"`
	Email         string    `json:"email"`
	Password      string    `json:"password,omitempty"`
	Rol           string    `json:"rol"`
	Activo        bool      `json:"activo"`
	FechaCreacion time.Time `json:"fecha_creacion"`
}

func limpiarUsuario(usuario Usuario) Usuario {
	usuario.Password = ""
	return usuario
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func validarUsuario(usuario Usuario, requierePassword bool) error {
	if strings.TrimSpace(usuario.Nombre) == "" {
		return errors.New("el nombre es obligatorio")
	}
	if strings.TrimSpace(usuario.Email) == "" {
		return errors.New("el email es obligatorio")
	}
	if !strings.Contains(usuario.Email, "@") {
		return errors.New("el email no tiene un formato válido")
	}
	if requierePassword && len(usuario.Password) < 6 {
		return errors.New("la contraseña debe tener mínimo 6 caracteres")
	}
	if usuario.Rol == "" {
		usuario.Rol = "usuario"
	}
	if usuario.Rol != "admin" && usuario.Rol != "usuario" {
		return errors.New("el rol debe ser admin o usuario")
	}
	return nil
}

func GetAllUsuarios() ([]Usuario, error) {
	usuarios := []Usuario{}

	DB, err := db.Connect()
	if err != nil {
		return nil, err
	}
	defer DB.Close()

	filas, err := DB.Query(`
		SELECT id, nombre, email, rol, activo, fecha_creacion
		FROM usuarios
		ORDER BY id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	for filas.Next() {
		var usuario Usuario
		err := filas.Scan(
			&usuario.ID,
			&usuario.Nombre,
			&usuario.Email,
			&usuario.Rol,
			&usuario.Activo,
			&usuario.FechaCreacion,
		)
		if err != nil {
			return nil, err
		}
		usuarios = append(usuarios, usuario)
	}

	if err := filas.Err(); err != nil {
		return nil, err
	}

	return usuarios, nil
}

func GetUsuarioByID(id int) (Usuario, error) {
	var usuario Usuario

	DB, err := db.Connect()
	if err != nil {
		return usuario, err
	}
	defer DB.Close()

	err = DB.QueryRow(`
		SELECT id, nombre, email, rol, activo, fecha_creacion
		FROM usuarios
		WHERE id = $1
	`, id).Scan(
		&usuario.ID,
		&usuario.Nombre,
		&usuario.Email,
		&usuario.Rol,
		&usuario.Activo,
		&usuario.FechaCreacion,
	)

	return usuario, err
}

func CrearUsuario(usuario Usuario) (Usuario, error) {
	usuario.Nombre = strings.TrimSpace(usuario.Nombre)
	usuario.Email = strings.ToLower(strings.TrimSpace(usuario.Email))
	if usuario.Rol == "" {
		usuario.Rol = "usuario"
	}
	usuario.Activo = true

	if err := validarUsuario(usuario, true); err != nil {
		return Usuario{}, err
	}

	passwordHash, err := hashPassword(usuario.Password)
	if err != nil {
		return Usuario{}, err
	}

	DB, err := db.Connect()
	if err != nil {
		return Usuario{}, err
	}
	defer DB.Close()

	err = DB.QueryRow(`
		INSERT INTO usuarios (nombre, email, password, rol, activo)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, nombre, email, rol, activo, fecha_creacion
	`, usuario.Nombre, usuario.Email, passwordHash, usuario.Rol, usuario.Activo).Scan(
		&usuario.ID,
		&usuario.Nombre,
		&usuario.Email,
		&usuario.Rol,
		&usuario.Activo,
		&usuario.FechaCreacion,
	)
	if err != nil {
		return Usuario{}, err
	}

	return limpiarUsuario(usuario), nil
}

func ActualizarUsuario(id int, usuario Usuario) (Usuario, error) {
	usuario.Nombre = strings.TrimSpace(usuario.Nombre)
	usuario.Email = strings.ToLower(strings.TrimSpace(usuario.Email))
	if usuario.Rol == "" {
		usuario.Rol = "usuario"
	}

	if err := validarUsuario(usuario, false); err != nil {
		return Usuario{}, err
	}

	DB, err := db.Connect()
	if err != nil {
		return Usuario{}, err
	}
	defer DB.Close()

	err = DB.QueryRow(`
		UPDATE usuarios
		SET nombre = $1, email = $2, rol = $3, activo = $4
		WHERE id = $5
		RETURNING id, nombre, email, rol, activo, fecha_creacion
	`, usuario.Nombre, usuario.Email, usuario.Rol, usuario.Activo, id).Scan(
		&usuario.ID,
		&usuario.Nombre,
		&usuario.Email,
		&usuario.Rol,
		&usuario.Activo,
		&usuario.FechaCreacion,
	)
	if err != nil {
		return Usuario{}, err
	}

	return limpiarUsuario(usuario), nil
}

func CambiarPasswordUsuario(id int, nuevaPassword string) error {
	if len(nuevaPassword) < 6 {
		return errors.New("la contraseña debe tener mínimo 6 caracteres")
	}

	passwordHash, err := hashPassword(nuevaPassword)
	if err != nil {
		return err
	}

	DB, err := db.Connect()
	if err != nil {
		return err
	}
	defer DB.Close()

	resultado, err := DB.Exec(`UPDATE usuarios SET password = $1 WHERE id = $2`, passwordHash, id)
	if err != nil {
		return err
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return err
	}
	if filas == 0 {
		return errors.New("usuario no encontrado")
	}

	return nil
}

func EliminarUsuario(id int) error {
	DB, err := db.Connect()
	if err != nil {
		return err
	}
	defer DB.Close()

	resultado, err := DB.Exec(`UPDATE usuarios SET activo = false WHERE id = $1`, id)
	if err != nil {
		return err
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return err
	}
	if filas == 0 {
		return errors.New("usuario no encontrado")
	}

	return nil
}

func LoginUsuario(email string, password string) (Usuario, error) {
	var usuario Usuario
	var passwordHash string

	DB, err := db.Connect()
	if err != nil {
		return usuario, err
	}
	defer DB.Close()

	err = DB.QueryRow(`
		SELECT id, nombre, email, password, rol, activo, fecha_creacion
		FROM usuarios
		WHERE LOWER(email) = LOWER($1)
	`, strings.TrimSpace(email)).Scan(
		&usuario.ID,
		&usuario.Nombre,
		&usuario.Email,
		&passwordHash,
		&usuario.Rol,
		&usuario.Activo,
		&usuario.FechaCreacion,
	)
	if err == sql.ErrNoRows {
		return usuario, errors.New("email o contraseña incorrectos")
	}
	if err != nil {
		return usuario, err
	}
	if !usuario.Activo {
		return usuario, errors.New("el usuario se encuentra inactivo")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)); err != nil {
		return usuario, errors.New("email o contraseña incorrectos")
	}

	return limpiarUsuario(usuario), nil
}

func SeedAdminUser() error {
	adminName := os.Getenv("ADMIN_NAME")
	adminEmail := os.Getenv("ADMIN_EMAIL")
	adminPassword := os.Getenv("ADMIN_PASSWORD")

	if adminName == "" {
		adminName = "Administrador"
	}
	if adminEmail == "" {
		adminEmail = "admin@biblioteca.com"
	}
	if adminPassword == "" {
		adminPassword = "admin123"
	}

	DB, err := db.Connect()
	if err != nil {
		return err
	}
	defer DB.Close()

	var existe int
	err = DB.QueryRow(`SELECT COUNT(*) FROM usuarios WHERE LOWER(email) = LOWER($1)`, adminEmail).Scan(&existe)
	if err != nil {
		return err
	}
	if existe > 0 {
		return nil
	}

	passwordHash, err := hashPassword(adminPassword)
	if err != nil {
		return err
	}

	_, err = DB.Exec(`
		INSERT INTO usuarios (nombre, email, password, rol, activo)
		VALUES ($1, $2, $3, 'admin', true)
	`, adminName, strings.ToLower(adminEmail), passwordHash)
	return err
}
