package models

import (
	"errors"
	"fmt"
	"os"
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

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func CompararPassword(hash string, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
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

func GetUsuarioByEmailConPassword(email string) (Usuario, error) {
	var usuario Usuario

	DB, err := db.Connect()
	if err != nil {
		return usuario, err
	}
	defer DB.Close()

	err = DB.QueryRow(`
		SELECT id, nombre, email, password, rol, activo, fecha_creacion
		FROM usuarios
		WHERE email = $1
	`, email).Scan(
		&usuario.ID,
		&usuario.Nombre,
		&usuario.Email,
		&usuario.Password,
		&usuario.Rol,
		&usuario.Activo,
		&usuario.FechaCreacion,
	)

	return usuario, err
}

func CrearUsuario(usuario Usuario) (Usuario, error) {
	if usuario.Nombre == "" || usuario.Email == "" || usuario.Password == "" {
		return Usuario{}, errors.New("nombre, email y password son obligatorios")
	}

	if usuario.Rol == "" {
		usuario.Rol = "usuario"
	}

	if usuario.Rol != "admin" && usuario.Rol != "usuario" {
		return Usuario{}, errors.New("rol inválido")
	}

	// En un registro nuevo el usuario queda activo por defecto.
	usuario.Activo = true

	hash, err := HashPassword(usuario.Password)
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
	`, usuario.Nombre, usuario.Email, hash, usuario.Rol, usuario.Activo).Scan(
		&usuario.ID,
		&usuario.Nombre,
		&usuario.Email,
		&usuario.Rol,
		&usuario.Activo,
		&usuario.FechaCreacion,
	)

	usuario.Password = ""
	return usuario, err
}

func ActualizarUsuario(id int, usuario Usuario) (Usuario, error) {
	if usuario.Nombre == "" || usuario.Email == "" {
		return Usuario{}, errors.New("nombre y email son obligatorios")
	}

	if usuario.Rol == "" {
		usuario.Rol = "usuario"
	}

	if usuario.Rol != "admin" && usuario.Rol != "usuario" {
		return Usuario{}, errors.New("rol inválido")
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

	usuario.Password = ""
	return usuario, err
}

func ActualizarPasswordUsuario(id int, password string) error {
	if password == "" {
		return errors.New("la nueva contraseña es obligatoria")
	}

	hash, err := HashPassword(password)
	if err != nil {
		return err
	}

	DB, err := db.Connect()
	if err != nil {
		return err
	}
	defer DB.Close()

	resultado, err := DB.Exec(`
		UPDATE usuarios
		SET password = $1
		WHERE id = $2
	`, hash, id)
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

	resultado, err := DB.Exec(`DELETE FROM usuarios WHERE id = $1`, id)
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
	usuario, err := GetUsuarioByEmailConPassword(email)
	if err != nil {
		return Usuario{}, errors.New("credenciales inválidas")
	}

	if !usuario.Activo {
		return Usuario{}, errors.New("usuario inactivo")
	}

	if err := CompararPassword(usuario.Password, password); err != nil {
		return Usuario{}, errors.New("credenciales inválidas")
	}

	usuario.Password = ""
	return usuario, nil
}

func SeedAdminUser() error {
	DB, err := db.Connect()
	if err != nil {
		return err
	}
	defer DB.Close()

	var total int
	err = DB.QueryRow(`SELECT COUNT(*) FROM usuarios WHERE rol = 'admin'`).Scan(&total)
	if err != nil {
		return err
	}

	if total > 0 {
		return nil
	}

	nombre := os.Getenv("ADMIN_NAME")
	if nombre == "" {
		nombre = "Administrador"
	}

	email := os.Getenv("ADMIN_EMAIL")
	if email == "" {
		email = "admin@biblioteca.com"
	}

	password := os.Getenv("ADMIN_PASSWORD")
	if password == "" {
		password = "admin123"
	}

	hash, err := HashPassword(password)
	if err != nil {
		return err
	}

	_, err = DB.Exec(`
		INSERT INTO usuarios (nombre, email, password, rol, activo)
		VALUES ($1, $2, $3, 'admin', true)
	`, nombre, email, hash)
	if err != nil {
		return fmt.Errorf("no se pudo crear el admin inicial: %w", err)
	}

	return nil
}
