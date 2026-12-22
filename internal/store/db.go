package store

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

const visibleTo = "(p.user_id = ? OR p.guardian_id = ? OR p.id IN (SELECT patient_id FROM doctor_patients WHERE doctor_id = ?))"

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) DB() *sql.DB {
	return s.db
}

func (s *Store) migrate() error {
	statements := []string{
		`DROP TABLE IF EXISTS export_jobs`,
		`DROP TABLE IF EXISTS insurance_claims`,
		`DROP TABLE IF EXISTS consultation_messages`,
		`DROP TABLE IF EXISTS consultations`,
		`DROP TABLE IF EXISTS documents`,
		`DROP TABLE IF EXISTS lab_results`,
		`DROP TABLE IF EXISTS appointments`,
		`DROP TABLE IF EXISTS prescriptions`,
		`DROP TABLE IF EXISTS clinical_notes`,
		`DROP TABLE IF EXISTS medical_records`,
		`DROP TABLE IF EXISTS doctor_patients`,
		`DROP TABLE IF EXISTS patients`,
		`DROP TABLE IF EXISTS users`,
		`CREATE TABLE users (
			id INTEGER PRIMARY KEY,
			email TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			full_name TEXT NOT NULL,
			role TEXT NOT NULL
		)`,
		`CREATE TABLE patients (
			id INTEGER PRIMARY KEY,
			user_id INTEGER REFERENCES users(id),
			guardian_id INTEGER REFERENCES users(id),
			full_name TEXT NOT NULL,
			date_of_birth TEXT NOT NULL,
			insurance_number TEXT NOT NULL,
			blood_type TEXT NOT NULL,
			allergies TEXT NOT NULL,
			emergency_contact TEXT NOT NULL
		)`,
		`CREATE TABLE doctor_patients (
			doctor_id INTEGER NOT NULL REFERENCES users(id),
			patient_id INTEGER NOT NULL REFERENCES patients(id),
			PRIMARY KEY (doctor_id, patient_id)
		)`,
		`CREATE TABLE medical_records (
			id INTEGER PRIMARY KEY,
			patient_id INTEGER NOT NULL REFERENCES patients(id),
			doctor_id INTEGER NOT NULL REFERENCES users(id),
			title TEXT NOT NULL,
			diagnosis TEXT NOT NULL,
			summary TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE clinical_notes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			record_id INTEGER NOT NULL REFERENCES medical_records(id),
			author_id INTEGER NOT NULL REFERENCES users(id),
			body TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE prescriptions (
			id INTEGER PRIMARY KEY,
			patient_id INTEGER NOT NULL REFERENCES patients(id),
			medication TEXT NOT NULL,
			dosage TEXT NOT NULL,
			refills_left INTEGER NOT NULL,
			refill_requested INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL
		)`,
		`CREATE TABLE appointments (
			id INTEGER PRIMARY KEY,
			patient_id INTEGER NOT NULL REFERENCES patients(id),
			doctor_id INTEGER NOT NULL REFERENCES users(id),
			scheduled_at TEXT NOT NULL,
			location TEXT NOT NULL,
			reason TEXT NOT NULL,
			status TEXT NOT NULL
		)`,
		`CREATE TABLE lab_results (
			id INTEGER PRIMARY KEY,
			patient_id INTEGER NOT NULL REFERENCES patients(id),
			test_name TEXT NOT NULL,
			result_value TEXT NOT NULL,
			unit TEXT NOT NULL,
			reference_range TEXT NOT NULL,
			flag TEXT NOT NULL,
			collected_at TEXT NOT NULL
		)`,
		`CREATE TABLE documents (
			id INTEGER PRIMARY KEY,
			patient_id INTEGER NOT NULL REFERENCES patients(id),
			title TEXT NOT NULL,
			filename TEXT NOT NULL,
			stored_path TEXT NOT NULL,
			uploaded_at TEXT NOT NULL
		)`,
		`CREATE TABLE consultations (
			id INTEGER PRIMARY KEY,
			patient_id INTEGER NOT NULL REFERENCES patients(id),
			doctor_id INTEGER NOT NULL REFERENCES users(id),
			topic TEXT NOT NULL,
			status TEXT NOT NULL
		)`,
		`CREATE TABLE consultation_messages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			consultation_id INTEGER NOT NULL REFERENCES consultations(id),
			sender_id INTEGER NOT NULL REFERENCES users(id),
			sender_name TEXT NOT NULL,
			body TEXT NOT NULL,
			sent_at TEXT NOT NULL
		)`,
		`CREATE TABLE insurance_claims (
			id INTEGER PRIMARY KEY,
			patient_id INTEGER NOT NULL REFERENCES patients(id),
			provider TEXT NOT NULL,
			service_date TEXT NOT NULL,
			amount REAL NOT NULL,
			status TEXT NOT NULL,
			decision_note TEXT NOT NULL
		)`,
		`CREATE TABLE export_jobs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			requested_by INTEGER NOT NULL REFERENCES users(id),
			patient_id INTEGER NOT NULL,
			status TEXT NOT NULL,
			file_path TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		)`,
	}
	for _, stmt := range statements {
		if _, err := s.db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}
