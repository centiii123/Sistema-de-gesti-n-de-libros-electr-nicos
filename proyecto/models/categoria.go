package models

import (
	"errors"
	"time"

	"sistema_libros_electronicos/db"
)

type Categoria struct {
	ID            int       `json:"id"`
	Nombre        string    `json:"nombre"`
	Descripcion   string    `json:"descripcion"`
	Activo        bool      `json:"activo"`
	FechaCreacion time.Time `json:"fecha_creacion"`
}

func GetAllCategorias() ([]Categoria, error) {
	categorias := []Categoria{}

	DB, err := db.Connect()
	if err != nil {
		return nil, err
	}
	defer DB.Close()

	filas, err := DB.Query(`
		SELECT id, nombre, COALESCE(descripcion, ''), activo, fecha_creacion
		FROM categorias
		ORDER BY id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	for filas.Next() {
		var categoria Categoria
		err := filas.Scan(
			&categoria.ID,
			&categoria.Nombre,
			&categoria.Descripcion,
			&categoria.Activo,
			&categoria.FechaCreacion,
		)
		if err != nil {
			return nil, err
		}
		categorias = append(categorias, categoria)
	}

	if err := filas.Err(); err != nil {
		return nil, err
	}

	return categorias, nil
}

func GetCategoriaByID(id int) (Categoria, error) {
	var categoria Categoria

	DB, err := db.Connect()
	if err != nil {
		return categoria, err
	}
	defer DB.Close()

	err = DB.QueryRow(`
		SELECT id, nombre, COALESCE(descripcion, ''), activo, fecha_creacion
		FROM categorias
		WHERE id = $1
	`, id).Scan(
		&categoria.ID,
		&categoria.Nombre,
		&categoria.Descripcion,
		&categoria.Activo,
		&categoria.FechaCreacion,
	)

	return categoria, err
}

func CrearCategoria(categoria Categoria) (Categoria, error) {
	if categoria.Nombre == "" {
		return Categoria{}, errors.New("el nombre de la categoría es obligatorio")
	}

	categoria.Activo = true

	DB, err := db.Connect()
	if err != nil {
		return Categoria{}, err
	}
	defer DB.Close()

	err = DB.QueryRow(`
		INSERT INTO categorias (nombre, descripcion, activo)
		VALUES ($1, $2, $3)
		RETURNING id, nombre, COALESCE(descripcion, ''), activo, fecha_creacion
	`, categoria.Nombre, categoria.Descripcion, categoria.Activo).Scan(
		&categoria.ID,
		&categoria.Nombre,
		&categoria.Descripcion,
		&categoria.Activo,
		&categoria.FechaCreacion,
	)

	return categoria, err
}

func ActualizarCategoria(id int, categoria Categoria) (Categoria, error) {
	if categoria.Nombre == "" {
		return Categoria{}, errors.New("el nombre de la categoría es obligatorio")
	}

	DB, err := db.Connect()
	if err != nil {
		return Categoria{}, err
	}
	defer DB.Close()

	err = DB.QueryRow(`
		UPDATE categorias
		SET nombre = $1, descripcion = $2, activo = $3
		WHERE id = $4
		RETURNING id, nombre, COALESCE(descripcion, ''), activo, fecha_creacion
	`, categoria.Nombre, categoria.Descripcion, categoria.Activo, id).Scan(
		&categoria.ID,
		&categoria.Nombre,
		&categoria.Descripcion,
		&categoria.Activo,
		&categoria.FechaCreacion,
	)

	return categoria, err
}

func EliminarCategoria(id int) error {
	DB, err := db.Connect()
	if err != nil {
		return err
	}
	defer DB.Close()

	resultado, err := DB.Exec(`UPDATE categorias SET activo = false WHERE id = $1`, id)
	if err != nil {
		return err
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return err
	}
	if filas == 0 {
		return errors.New("categoría no encontrada")
	}

	return nil
}
