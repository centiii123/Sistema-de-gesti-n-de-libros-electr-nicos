package models

import "sistema_libros_electronicos/db"

type DashboardStats struct {
	Usuarios           int `json:"usuarios"`
	UsuariosActivos    int `json:"usuarios_activos"`
	Categorias         int `json:"categorias"`
	Libros             int `json:"libros"`
	Prestamos          int `json:"prestamos"`
	PrestamosActivos   int `json:"prestamos_activos"`
	PrestamosDevueltos int `json:"prestamos_devueltos"`
}

func GetDashboardStats() (DashboardStats, error) {
	var stats DashboardStats

	DB, err := db.Connect()
	if err != nil {
		return stats, err
	}
	defer DB.Close()

	err = DB.QueryRow(`SELECT COUNT(*) FROM usuarios`).Scan(&stats.Usuarios)
	if err != nil {
		return stats, err
	}
	err = DB.QueryRow(`SELECT COUNT(*) FROM usuarios WHERE activo = true`).Scan(&stats.UsuariosActivos)
	if err != nil {
		return stats, err
	}
	err = DB.QueryRow(`SELECT COUNT(*) FROM categorias WHERE activo = true`).Scan(&stats.Categorias)
	if err != nil {
		return stats, err
	}
	err = DB.QueryRow(`SELECT COUNT(*) FROM libros WHERE activo = true`).Scan(&stats.Libros)
	if err != nil {
		return stats, err
	}
	err = DB.QueryRow(`SELECT COUNT(*) FROM prestamos`).Scan(&stats.Prestamos)
	if err != nil {
		return stats, err
	}
	err = DB.QueryRow(`SELECT COUNT(*) FROM prestamos WHERE estado IN ('aprobado', 'prestado')`).Scan(&stats.PrestamosActivos)
	if err != nil {
		return stats, err
	}
	err = DB.QueryRow(`SELECT COUNT(*) FROM prestamos WHERE estado = 'devuelto'`).Scan(&stats.PrestamosDevueltos)
	if err != nil {
		return stats, err
	}

	return stats, nil
}
