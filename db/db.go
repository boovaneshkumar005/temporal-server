package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

// Database interface for dependency injection
type Database interface {
	RegisterPatient(ctx context.Context, name string) (int, error)
	DoctorConsultation(ctx context.Context, patientID int, notes string) (int, error)
	GenerateBill(ctx context.Context, patientID int, amount float64) (int, error)
	QueryRow(query string, args ...interface{}) *sql.Row
}

// Postgres implementation
type PostgresDB struct {
	conn *sql.DB
}

func NewPostgresDB() (*PostgresDB, error) {
	// To connect a database
	err := godotenv.Load(".env")
	if err != nil {
		log.Println(err)
		return nil, err
	} else {
		log.Println("env loaded")
	}
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", os.Getenv("user"), os.Getenv("password"), os.Getenv("host"), os.Getenv("port"), os.Getenv("dbname"))
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	if err = db.Ping(); err != nil {
		return nil, err
	}
	return &PostgresDB{conn: db}, nil
}

func (p *PostgresDB) Conn() *sql.DB {
	return p.conn
}

// Implement Database interface
func (p *PostgresDB) RegisterPatient(ctx context.Context, name string) (int, error) {
	tx, err := p.conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	var id int
	err = tx.QueryRowContext(ctx, "INSERT INTO patients(name) VALUES($1) RETURNING id", name).Scan(&id)
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	return id, tx.Commit()
}

func (p *PostgresDB) DoctorConsultation(ctx context.Context, patientID int, notes string) (int, error) {
	tx, err := p.conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	var id int
	err = tx.QueryRowContext(ctx, "INSERT INTO consultations(patient_id, notes) VALUES($1,$2) RETURNING id", patientID, notes).Scan(&id)
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	return id, tx.Commit()
}

func (p *PostgresDB) GenerateBill(ctx context.Context, patientID int, amount float64) (int, error) {
	tx, err := p.conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	var id int
	err = tx.QueryRowContext(ctx, "INSERT INTO bills(patient_id, amount) VALUES($1,$2) RETURNING id", patientID, amount).Scan(&id)
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	return id, tx.Commit()
}

func (p *PostgresDB) QueryRow(query string, args ...interface{}) *sql.Row {
	return p.conn.QueryRow(query, args...)
}
