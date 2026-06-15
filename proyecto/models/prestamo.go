package models

import (
	"database/sql"
	"errors"
	"time"

	"sistema_libros_electronicos/db"
)

type Prestamo struct {
	ID              int        `json:"id"`
	UsuarioID       int        `json:"id_usuario"`
	LibroID         int        `json:"id_libro"`
	FechaPrestamo   time.Time  `json:"fecha_prestamo"`
	FechaDevolucion *time.Time `json:"fecha_devolucion,omitempty"`
	Estado          string     `json:"estado"`
	UsuarioNombre   string     `json:"usuario_nombre,omitempty"`
	LibroTitulo     string     `json:"libro_titulo,omitempty"`
}

// Modelo de préstamos virtuales.
// Queda listo para cuando se programe el módulo de préstamos en handlers y vistas.
func GetAllPrestamos() ([]Prestamo, error) {
	prestamos := []Prestamo{}

	DB, err := db.Connect()
	if err != nil {
		return nil, err
	}
	defer DB.Close()

	filas, err := DB.Query(`
		SELECT p.id, p.id_usuario, p.id_libro, p.fecha_prestamo,
		       p.fecha_devolucion, p.estado,
		       u.nombre, l.titulo
		FROM prestamos p
		INNER JOIN usuarios u ON u.id = p.id_usuario
		INNER JOIN libros l ON l.id = p.id_libro
		ORDER BY p.id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	for filas.Next() {
		var prestamo Prestamo
		var devolucion sql.NullTime

		err := filas.Scan(
			&prestamo.ID,
			&prestamo.UsuarioID,
			&prestamo.LibroID,
			&prestamo.FechaPrestamo,
			&devolucion,
			&prestamo.Estado,
			&prestamo.UsuarioNombre,
			&prestamo.LibroTitulo,
		)
		if err != nil {
			return nil, err
		}

		if devolucion.Valid {
			prestamo.FechaDevolucion = &devolucion.Time
		}

		prestamos = append(prestamos, prestamo)
	}

	if err := filas.Err(); err != nil {
		return nil, err
	}

	return prestamos, nil
}

func CrearPrestamo(prestamo Prestamo) (Prestamo, error) {
	if prestamo.UsuarioID <= 0 || prestamo.LibroID <= 0 {
		return Prestamo{}, errors.New("usuario y libro son obligatorios")
	}

	DB, err := db.Connect()
	if err != nil {
		return Prestamo{}, err
	}
	defer DB.Close()

	err = DB.QueryRow(`
		INSERT INTO prestamos (id_usuario, id_libro, estado)
		VALUES ($1, $2, 'prestado')
		RETURNING id, id_usuario, id_libro, fecha_prestamo, estado
	`, prestamo.UsuarioID, prestamo.LibroID).Scan(
		&prestamo.ID,
		&prestamo.UsuarioID,
		&prestamo.LibroID,
		&prestamo.FechaPrestamo,
		&prestamo.Estado,
	)

	return prestamo, err
}

func RegistrarDevolucion(id int) error {
	DB, err := db.Connect()
	if err != nil {
		return err
	}
	defer DB.Close()

	resultado, err := DB.Exec(`
		UPDATE prestamos
		SET fecha_devolucion = CURRENT_TIMESTAMP, estado = 'devuelto'
		WHERE id = $1
	`, id)
	if err != nil {
		return err
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return err
	}
	if filas == 0 {
		return errors.New("préstamo no encontrado")
	}

	return nil
}
