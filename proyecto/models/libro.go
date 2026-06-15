package models

import (
	"database/sql"
	"errors"
	"time"

	"sistema_libros_electronicos/db"
)

type Libro struct {
	ID              int       `json:"id"`
	Titulo          string    `json:"titulo"`
	Autor           string    `json:"autor"`
	Descripcion     string    `json:"descripcion"`
	ArchivoURL      string    `json:"archivo_url"`
	PortadaURL      string    `json:"portada_url"`
	CategoriaID     int       `json:"id_categoria"`
	CategoriaNombre string    `json:"categoria_nombre,omitempty"`
	Activo          bool      `json:"activo"`
	FechaCreacion   time.Time `json:"fecha_creacion"`
}

// Modelo de libros electrónicos.
// Está preparado para usarlo cuando quieras programar el módulo completo de libros.
func GetAllLibros() ([]Libro, error) {
	libros := []Libro{}

	DB, err := db.Connect()
	if err != nil {
		return nil, err
	}
	defer DB.Close()

	filas, err := DB.Query(`
		SELECT l.id, l.titulo, l.autor, COALESCE(l.descripcion, ''),
		       COALESCE(l.archivo_url, ''), COALESCE(l.portada_url, ''),
		       COALESCE(l.id_categoria, 0), COALESCE(c.nombre, ''),
		       l.activo, l.fecha_creacion
		FROM libros l
		LEFT JOIN categorias c ON c.id = l.id_categoria
		ORDER BY l.id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	for filas.Next() {
		var libro Libro
		err := filas.Scan(
			&libro.ID,
			&libro.Titulo,
			&libro.Autor,
			&libro.Descripcion,
			&libro.ArchivoURL,
			&libro.PortadaURL,
			&libro.CategoriaID,
			&libro.CategoriaNombre,
			&libro.Activo,
			&libro.FechaCreacion,
		)
		if err != nil {
			return nil, err
		}
		libros = append(libros, libro)
	}

	if err := filas.Err(); err != nil {
		return nil, err
	}

	return libros, nil
}

func GetLibroByID(id int) (Libro, error) {
	var libro Libro

	DB, err := db.Connect()
	if err != nil {
		return libro, err
	}
	defer DB.Close()

	err = DB.QueryRow(`
		SELECT l.id, l.titulo, l.autor, COALESCE(l.descripcion, ''),
		       COALESCE(l.archivo_url, ''), COALESCE(l.portada_url, ''),
		       COALESCE(l.id_categoria, 0), COALESCE(c.nombre, ''),
		       l.activo, l.fecha_creacion
		FROM libros l
		LEFT JOIN categorias c ON c.id = l.id_categoria
		WHERE l.id = $1
	`, id).Scan(
		&libro.ID,
		&libro.Titulo,
		&libro.Autor,
		&libro.Descripcion,
		&libro.ArchivoURL,
		&libro.PortadaURL,
		&libro.CategoriaID,
		&libro.CategoriaNombre,
		&libro.Activo,
		&libro.FechaCreacion,
	)

	return libro, err
}

func CrearLibro(libro Libro) (Libro, error) {
	if libro.Titulo == "" || libro.Autor == "" {
		return Libro{}, errors.New("título y autor son obligatorios")
	}

	libro.Activo = true

	var categoria sql.NullInt64
	if libro.CategoriaID > 0 {
		categoria = sql.NullInt64{Int64: int64(libro.CategoriaID), Valid: true}
	}

	DB, err := db.Connect()
	if err != nil {
		return Libro{}, err
	}
	defer DB.Close()

	err = DB.QueryRow(`
		INSERT INTO libros (titulo, autor, descripcion, archivo_url, portada_url, id_categoria, activo)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, titulo, autor, COALESCE(descripcion, ''), COALESCE(archivo_url, ''),
		          COALESCE(portada_url, ''), COALESCE(id_categoria, 0), activo, fecha_creacion
	`, libro.Titulo, libro.Autor, libro.Descripcion, libro.ArchivoURL, libro.PortadaURL, categoria, libro.Activo).Scan(
		&libro.ID,
		&libro.Titulo,
		&libro.Autor,
		&libro.Descripcion,
		&libro.ArchivoURL,
		&libro.PortadaURL,
		&libro.CategoriaID,
		&libro.Activo,
		&libro.FechaCreacion,
	)

	return libro, err
}

func ActualizarLibro(id int, libro Libro) (Libro, error) {
	if libro.Titulo == "" || libro.Autor == "" {
		return Libro{}, errors.New("título y autor son obligatorios")
	}

	var categoria sql.NullInt64
	if libro.CategoriaID > 0 {
		categoria = sql.NullInt64{Int64: int64(libro.CategoriaID), Valid: true}
	}

	DB, err := db.Connect()
	if err != nil {
		return Libro{}, err
	}
	defer DB.Close()

	err = DB.QueryRow(`
		UPDATE libros
		SET titulo = $1, autor = $2, descripcion = $3, archivo_url = $4,
		    portada_url = $5, id_categoria = $6, activo = $7
		WHERE id = $8
		RETURNING id, titulo, autor, COALESCE(descripcion, ''), COALESCE(archivo_url, ''),
		          COALESCE(portada_url, ''), COALESCE(id_categoria, 0), activo, fecha_creacion
	`, libro.Titulo, libro.Autor, libro.Descripcion, libro.ArchivoURL, libro.PortadaURL, categoria, libro.Activo, id).Scan(
		&libro.ID,
		&libro.Titulo,
		&libro.Autor,
		&libro.Descripcion,
		&libro.ArchivoURL,
		&libro.PortadaURL,
		&libro.CategoriaID,
		&libro.Activo,
		&libro.FechaCreacion,
	)

	return libro, err
}

func EliminarLibro(id int) error {
	DB, err := db.Connect()
	if err != nil {
		return err
	}
	defer DB.Close()

	resultado, err := DB.Exec(`UPDATE libros SET activo = false WHERE id = $1`, id)
	if err != nil {
		return err
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return err
	}
	if filas == 0 {
		return errors.New("libro no encontrado")
	}

	return nil
}
