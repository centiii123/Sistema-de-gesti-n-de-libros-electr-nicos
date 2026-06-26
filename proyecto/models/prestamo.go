package models

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"sistema_libros_electronicos/db"
)

type Prestamo struct {
	ID               int        `json:"id"`
	UsuarioID        int        `json:"id_usuario"`
	LibroID          int        `json:"id_libro"`
	FechaPrestamo    time.Time  `json:"fecha_prestamo"`
	FechaDevolucion  *time.Time `json:"fecha_devolucion"`
	FechaRespuesta   *time.Time `json:"fecha_respuesta"`
	Estado           string     `json:"estado"`
	Observacion      string     `json:"observacion"`
	UsuarioNombre    string     `json:"usuario_nombre,omitempty"`
	UsuarioEmail     string     `json:"usuario_email,omitempty"`
	LibroTitulo      string     `json:"libro_titulo,omitempty"`
	LibroAutor       string     `json:"libro_autor,omitempty"`
	LibroDescripcion string     `json:"libro_descripcion,omitempty"`
}

type PrestamoObservacion struct {
	Observacion string `json:"observacion"`
}

func scanPrestamo(scanner interface{ Scan(dest ...any) error }) (Prestamo, error) {
	var prestamo Prestamo
	var fechaDevolucion sql.NullTime
	var fechaRespuesta sql.NullTime
	err := scanner.Scan(
		&prestamo.ID,
		&prestamo.UsuarioID,
		&prestamo.LibroID,
		&prestamo.FechaPrestamo,
		&fechaDevolucion,
		&fechaRespuesta,
		&prestamo.Estado,
		&prestamo.Observacion,
		&prestamo.UsuarioNombre,
		&prestamo.UsuarioEmail,
		&prestamo.LibroTitulo,
		&prestamo.LibroAutor,
		&prestamo.LibroDescripcion,
	)
	if err != nil {
		return Prestamo{}, err
	}
	if fechaDevolucion.Valid {
		prestamo.FechaDevolucion = &fechaDevolucion.Time
	}
	if fechaRespuesta.Valid {
		prestamo.FechaRespuesta = &fechaRespuesta.Time
	}
	return prestamo, nil
}

func prestamosSelectBase() string {
	return `
		SELECT p.id, p.id_usuario, p.id_libro, p.fecha_prestamo, p.fecha_devolucion,
		       p.fecha_respuesta, p.estado, COALESCE(p.observacion, ''),
		       u.nombre, u.email, l.titulo, l.autor, COALESCE(l.descripcion, '')
		FROM prestamos p
		INNER JOIN usuarios u ON u.id = p.id_usuario
		INNER JOIN libros l ON l.id = p.id_libro
	`
}

func GetAllPrestamos() ([]Prestamo, error) {
	prestamos := []Prestamo{}

	DB, err := db.Connect()
	if err != nil {
		return nil, err
	}
	defer DB.Close()

	filas, err := DB.Query(prestamosSelectBase() + ` ORDER BY p.id DESC`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	for filas.Next() {
		prestamo, err := scanPrestamo(filas)
		if err != nil {
			return nil, err
		}
		prestamos = append(prestamos, prestamo)
	}

	if err := filas.Err(); err != nil {
		return nil, err
	}

	return prestamos, nil
}

func GetPrestamosByUsuario(usuarioID int) ([]Prestamo, error) {
	prestamos := []Prestamo{}

	DB, err := db.Connect()
	if err != nil {
		return nil, err
	}
	defer DB.Close()

	filas, err := DB.Query(prestamosSelectBase()+`
		WHERE p.id_usuario = $1
		ORDER BY p.id DESC
	`, usuarioID)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	for filas.Next() {
		prestamo, err := scanPrestamo(filas)
		if err != nil {
			return nil, err
		}
		prestamos = append(prestamos, prestamo)
	}

	if err := filas.Err(); err != nil {
		return nil, err
	}

	return prestamos, nil
}

func GetPrestamoByID(id int) (Prestamo, error) {
	DB, err := db.Connect()
	if err != nil {
		return Prestamo{}, err
	}
	defer DB.Close()

	return scanPrestamo(DB.QueryRow(prestamosSelectBase()+` WHERE p.id = $1`, id))
}

func validarUsuarioYLibroPrestamo(DB *sql.DB, usuarioID int, libroID int) error {
	if usuarioID <= 0 {
		return errors.New("debe seleccionar un usuario")
	}
	if libroID <= 0 {
		return errors.New("debe seleccionar un libro")
	}

	var usuarioActivo bool
	err := DB.QueryRow(`SELECT activo FROM usuarios WHERE id = $1`, usuarioID).Scan(&usuarioActivo)
	if err == sql.ErrNoRows {
		return errors.New("usuario no encontrado")
	}
	if err != nil {
		return err
	}
	if !usuarioActivo {
		return errors.New("no se puede prestar a un usuario inactivo")
	}

	var libroActivo bool
	err = DB.QueryRow(`SELECT activo FROM libros WHERE id = $1`, libroID).Scan(&libroActivo)
	if err == sql.ErrNoRows {
		return errors.New("libro no encontrado")
	}
	if err != nil {
		return err
	}
	if !libroActivo {
		return errors.New("no se puede prestar un libro inactivo")
	}

	return nil
}

func tienePrestamoPendienteOAprobado(DB *sql.DB, usuarioID int, libroID int) (bool, error) {
	var existe int
	err := DB.QueryRow(`
		SELECT COUNT(*)
		FROM prestamos
		WHERE id_usuario = $1
		  AND id_libro = $2
		  AND estado IN ('solicitado', 'aprobado', 'prestado')
	`, usuarioID, libroID).Scan(&existe)
	return existe > 0, err
}

func CrearPrestamo(prestamo Prestamo) (Prestamo, error) {
	DB, err := db.Connect()
	if err != nil {
		return Prestamo{}, err
	}
	defer DB.Close()

	if err := validarUsuarioYLibroPrestamo(DB, prestamo.UsuarioID, prestamo.LibroID); err != nil {
		return Prestamo{}, err
	}

	existe, err := tienePrestamoPendienteOAprobado(DB, prestamo.UsuarioID, prestamo.LibroID)
	if err != nil {
		return Prestamo{}, err
	}
	if existe {
		return Prestamo{}, errors.New("este usuario ya tiene una solicitud o préstamo activo para este libro")
	}

	err = DB.QueryRow(`
		INSERT INTO prestamos (id_usuario, id_libro, estado, fecha_respuesta, observacion)
		VALUES ($1, $2, 'aprobado', CURRENT_TIMESTAMP, 'Préstamo creado directamente por el administrador')
		RETURNING id
	`, prestamo.UsuarioID, prestamo.LibroID).Scan(&prestamo.ID)
	if err != nil {
		return Prestamo{}, err
	}

	return GetPrestamoByID(prestamo.ID)
}

func SolicitarPrestamo(usuarioID int, libroID int) (Prestamo, error) {
	DB, err := db.Connect()
	if err != nil {
		return Prestamo{}, err
	}
	defer DB.Close()

	if err := validarUsuarioYLibroPrestamo(DB, usuarioID, libroID); err != nil {
		return Prestamo{}, err
	}

	existe, err := tienePrestamoPendienteOAprobado(DB, usuarioID, libroID)
	if err != nil {
		return Prestamo{}, err
	}
	if existe {
		return Prestamo{}, errors.New("ya solicitaste este libro o tienes un préstamo activo")
	}

	var id int
	err = DB.QueryRow(`
		INSERT INTO prestamos (id_usuario, id_libro, estado, observacion)
		VALUES ($1, $2, 'solicitado', 'Solicitud enviada por el usuario')
		RETURNING id
	`, usuarioID, libroID).Scan(&id)
	if err != nil {
		return Prestamo{}, err
	}

	return GetPrestamoByID(id)
}

func AprobarPrestamo(id int) (Prestamo, error) {
	DB, err := db.Connect()
	if err != nil {
		return Prestamo{}, err
	}
	defer DB.Close()

	resultado, err := DB.Exec(`
		UPDATE prestamos
		SET estado = 'aprobado', fecha_respuesta = CURRENT_TIMESTAMP,
		    observacion = 'Solicitud aprobada por el administrador'
		WHERE id = $1 AND estado = 'solicitado'
	`, id)
	if err != nil {
		return Prestamo{}, err
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return Prestamo{}, err
	}
	if filas == 0 {
		return Prestamo{}, errors.New("solo se pueden aprobar solicitudes pendientes")
	}

	return GetPrestamoByID(id)
}

func RechazarPrestamo(id int, observacion string) (Prestamo, error) {
	observacion = strings.TrimSpace(observacion)
	if observacion == "" {
		observacion = "Solicitud rechazada por el administrador"
	}

	DB, err := db.Connect()
	if err != nil {
		return Prestamo{}, err
	}
	defer DB.Close()

	resultado, err := DB.Exec(`
		UPDATE prestamos
		SET estado = 'rechazado', fecha_respuesta = CURRENT_TIMESTAMP,
		    observacion = $2
		WHERE id = $1 AND estado = 'solicitado'
	`, id, observacion)
	if err != nil {
		return Prestamo{}, err
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return Prestamo{}, err
	}
	if filas == 0 {
		return Prestamo{}, errors.New("solo se pueden rechazar solicitudes pendientes")
	}

	return GetPrestamoByID(id)
}

func DevolverPrestamo(id int) (Prestamo, error) {
	DB, err := db.Connect()
	if err != nil {
		return Prestamo{}, err
	}
	defer DB.Close()

	resultado, err := DB.Exec(`
		UPDATE prestamos
		SET fecha_devolucion = CURRENT_TIMESTAMP, estado = 'devuelto'
		WHERE id = $1 AND estado IN ('aprobado', 'prestado')
	`, id)
	if err != nil {
		return Prestamo{}, err
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return Prestamo{}, err
	}
	if filas == 0 {
		return Prestamo{}, errors.New("préstamo no encontrado o no se encuentra aprobado")
	}

	return GetPrestamoByID(id)
}

func EliminarPrestamo(id int) error {
	DB, err := db.Connect()
	if err != nil {
		return err
	}
	defer DB.Close()

	resultado, err := DB.Exec(`DELETE FROM prestamos WHERE id = $1`, id)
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

func GetLibroPrestadoParaLectura(usuarioID int, prestamoID int) (Libro, error) {
	var libro Libro

	DB, err := db.Connect()
	if err != nil {
		return libro, err
	}
	defer DB.Close()

	err = DB.QueryRow(`
		SELECT l.id, l.titulo, l.autor, COALESCE(l.descripcion, ''),
		       COALESCE(l.archivo_url, ''), COALESCE(l.portada_url, ''),
		       COALESCE(l.contenido, ''), COALESCE(l.id_categoria, 0), COALESCE(c.nombre, ''),
		       l.activo, l.fecha_creacion
		FROM prestamos p
		INNER JOIN libros l ON l.id = p.id_libro
		LEFT JOIN categorias c ON c.id = l.id_categoria
		WHERE p.id = $1
		  AND p.id_usuario = $2
		  AND p.estado IN ('aprobado', 'prestado')
		  AND l.activo = TRUE
	`, prestamoID, usuarioID).Scan(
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
	if err == sql.ErrNoRows {
		return libro, errors.New("este libro aún no fue aprobado para lectura")
	}
	libro.TienePDF = strings.HasPrefix(strings.TrimSpace(libro.ArchivoURL), "uploads/libros/")
	return libro, err
}
