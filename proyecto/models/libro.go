package models

import (
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"time"

	"sistema_libros_electronicos/db"
)

type Libro struct {
	ID              int       `json:"id"`
	Titulo          string    `json:"titulo"`
	Autor           string    `json:"autor"`
	Descripcion     string    `json:"descripcion"`
	ArchivoURL      string    `json:"archivo_url,omitempty"` // Ruta interna del PDF guardado en uploads/libros.
	TienePDF        bool      `json:"tiene_pdf"`
	PortadaURL      string    `json:"portada_url"`
	Contenido       string    `json:"contenido,omitempty"`
	CategoriaID     int       `json:"id_categoria"`
	CategoriaNombre string    `json:"categoria_nombre,omitempty"`
	Activo          bool      `json:"activo"`
	FechaCreacion   time.Time `json:"fecha_creacion"`
}

func validarLibro(libro Libro) error {
	if strings.TrimSpace(libro.Titulo) == "" {
		return errors.New("el título es obligatorio")
	}
	if strings.TrimSpace(libro.Autor) == "" {
		return errors.New("el autor es obligatorio")
	}
	return nil
}

func nullCategoria(id int) sql.NullInt64 {
	if id <= 0 {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(id), Valid: true}
}

func scanLibro(scanner interface{ Scan(dest ...any) error }) (Libro, error) {
	var libro Libro
	err := scanner.Scan(
		&libro.ID,
		&libro.Titulo,
		&libro.Autor,
		&libro.Descripcion,
		&libro.ArchivoURL,
		&libro.PortadaURL,
		&libro.Contenido,
		&libro.CategoriaID,
		&libro.CategoriaNombre,
		&libro.Activo,
		&libro.FechaCreacion,
	)
	libro.TienePDF = strings.HasPrefix(filepath.ToSlash(strings.TrimSpace(libro.ArchivoURL)), "uploads/libros/")
	return libro, err
}

func librosSelectBase() string {
	return `
		SELECT l.id, l.titulo, l.autor, COALESCE(l.descripcion, ''),
		       COALESCE(l.archivo_url, ''), COALESCE(l.portada_url, ''),
		       COALESCE(l.contenido, ''), COALESCE(l.id_categoria, 0), COALESCE(c.nombre, ''),
		       l.activo, l.fecha_creacion
		FROM libros l
		LEFT JOIN categorias c ON c.id = l.id_categoria
	`
}

func GetAllLibros() ([]Libro, error) {
	libros := []Libro{}

	DB, err := db.Connect()
	if err != nil {
		return nil, err
	}
	defer DB.Close()

	filas, err := DB.Query(librosSelectBase() + ` ORDER BY l.id DESC`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	for filas.Next() {
		libro, err := scanLibro(filas)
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
	DB, err := db.Connect()
	if err != nil {
		return Libro{}, err
	}
	defer DB.Close()

	return scanLibro(DB.QueryRow(librosSelectBase()+` WHERE l.id = $1`, id))
}

func CrearLibro(libro Libro) (Libro, error) {
	libro.Titulo = strings.TrimSpace(libro.Titulo)
	libro.Autor = strings.TrimSpace(libro.Autor)
	libro.Descripcion = strings.TrimSpace(libro.Descripcion)
	libro.ArchivoURL = strings.TrimSpace(libro.ArchivoURL)
	libro.PortadaURL = strings.TrimSpace(libro.PortadaURL)
	libro.Contenido = strings.TrimSpace(libro.Contenido)
	libro.Activo = true

	if err := validarLibro(libro); err != nil {
		return Libro{}, err
	}

	DB, err := db.Connect()
	if err != nil {
		return Libro{}, err
	}
	defer DB.Close()

	err = DB.QueryRow(`
		INSERT INTO libros (titulo, autor, descripcion, archivo_url, portada_url, contenido, id_categoria, activo)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`, libro.Titulo, libro.Autor, libro.Descripcion, libro.ArchivoURL, libro.PortadaURL, libro.Contenido, nullCategoria(libro.CategoriaID), libro.Activo).Scan(&libro.ID)
	if err != nil {
		return Libro{}, err
	}

	return GetLibroByID(libro.ID)
}

func ActualizarLibro(id int, libro Libro) (Libro, error) {
	libro.Titulo = strings.TrimSpace(libro.Titulo)
	libro.Autor = strings.TrimSpace(libro.Autor)
	libro.Descripcion = strings.TrimSpace(libro.Descripcion)
	libro.ArchivoURL = strings.TrimSpace(libro.ArchivoURL)
	libro.PortadaURL = strings.TrimSpace(libro.PortadaURL)
	libro.Contenido = strings.TrimSpace(libro.Contenido)

	if err := validarLibro(libro); err != nil {
		return Libro{}, err
	}

	DB, err := db.Connect()
	if err != nil {
		return Libro{}, err
	}
	defer DB.Close()

	resultado, err := DB.Exec(`
		UPDATE libros
		SET titulo = $1, autor = $2, descripcion = $3, archivo_url = $4,
		    portada_url = $5, contenido = $6, id_categoria = $7, activo = $8
		WHERE id = $9
	`, libro.Titulo, libro.Autor, libro.Descripcion, libro.ArchivoURL, libro.PortadaURL, libro.Contenido, nullCategoria(libro.CategoriaID), libro.Activo, id)
	if err != nil {
		return Libro{}, err
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return Libro{}, err
	}
	if filas == 0 {
		return Libro{}, errors.New("libro no encontrado")
	}

	return GetLibroByID(id)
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

func SeedLibros() error {
	DB, err := db.Connect()
	if err != nil {
		return err
	}
	defer DB.Close()

	_, err = DB.Exec(`
		INSERT INTO libros (titulo, autor, descripcion, archivo_url, portada_url, contenido, id_categoria, activo)
		SELECT 'Introducción a Go', 'Equipo Académico', 'Libro electrónico de introducción a Golang y servicios REST.', 'uploads/libros/introduccion_go.pdf', '',
		'Libro PDF de ejemplo guardado dentro del proyecto. Se lee desde un modal cuando el administrador aprueba el préstamo.',
		c.id, true
		FROM categorias c
		WHERE c.nombre = 'Programación'
		  AND NOT EXISTS (SELECT 1 FROM libros l WHERE l.titulo = 'Introducción a Go')
	`)
	if err != nil {
		return err
	}

	_, err = DB.Exec(`
		UPDATE libros
		SET archivo_url = 'uploads/libros/introduccion_go.pdf'
		WHERE titulo = 'Introducción a Go'
		  AND (archivo_url IS NULL OR archivo_url = '' OR archivo_url LIKE 'http%')
	`)
	return err
}
