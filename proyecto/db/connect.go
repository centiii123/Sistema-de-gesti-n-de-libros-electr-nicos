package db

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func getEnv(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func Connect() (*sql.DB, error) {
	_ = godotenv.Load()

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "postgres"),
		getEnv("DB_NAME", "biblioteca_electronica"),
		getEnv("DB_SSLMODE", "disable"),
	)

	DB, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err := DB.Ping(); err != nil {
		DB.Close()
		return nil, err
	}

	return DB, nil
}

func Migrate() error {
	DB, err := Connect()
	if err != nil {
		return err
	}
	defer DB.Close()

	schema := `
	CREATE TABLE IF NOT EXISTS usuarios (
		id SERIAL PRIMARY KEY,
		nombre VARCHAR(120) NOT NULL,
		email VARCHAR(150) UNIQUE NOT NULL,
		password TEXT NOT NULL,
		rol VARCHAR(20) NOT NULL DEFAULT 'usuario',
		activo BOOLEAN NOT NULL DEFAULT TRUE,
		fecha_creacion TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS categorias (
		id SERIAL PRIMARY KEY,
		nombre VARCHAR(120) UNIQUE NOT NULL,
		descripcion TEXT,
		activo BOOLEAN NOT NULL DEFAULT TRUE,
		fecha_creacion TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS libros (
		id SERIAL PRIMARY KEY,
		titulo VARCHAR(200) NOT NULL,
		autor VARCHAR(150) NOT NULL,
		descripcion TEXT,
		archivo_url TEXT,
		portada_url TEXT,
		contenido TEXT,
		id_categoria INTEGER REFERENCES categorias(id) ON UPDATE CASCADE ON DELETE SET NULL,
		activo BOOLEAN NOT NULL DEFAULT TRUE,
		fecha_creacion TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS prestamos (
		id SERIAL PRIMARY KEY,
		id_usuario INTEGER NOT NULL REFERENCES usuarios(id) ON UPDATE CASCADE ON DELETE CASCADE,
		id_libro INTEGER NOT NULL REFERENCES libros(id) ON UPDATE CASCADE ON DELETE CASCADE,
		fecha_prestamo TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		fecha_devolucion TIMESTAMP NULL,
		fecha_respuesta TIMESTAMP NULL,
		estado VARCHAR(30) NOT NULL DEFAULT 'solicitado',
		observacion TEXT
	);

	ALTER TABLE libros ADD COLUMN IF NOT EXISTS contenido TEXT;
	ALTER TABLE prestamos ADD COLUMN IF NOT EXISTS fecha_respuesta TIMESTAMP NULL;
	ALTER TABLE prestamos ADD COLUMN IF NOT EXISTS observacion TEXT;

	CREATE INDEX IF NOT EXISTS idx_prestamos_usuario ON prestamos(id_usuario);
	CREATE INDEX IF NOT EXISTS idx_prestamos_libro ON prestamos(id_libro);
	CREATE INDEX IF NOT EXISTS idx_prestamos_estado ON prestamos(estado);
	`

	_, err = DB.Exec(schema)
	return err
}
