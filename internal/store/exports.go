package store

import "time"

type ExportJob struct {
	ID          int64  `json:"id"`
	RequestedBy int64  `json:"-"`
	PatientID   int64  `json:"patientId"`
	Status      string `json:"status"`
	FilePath    string `json:"-"`
	CreatedAt   string `json:"createdAt"`
}

func (s *Store) CreateExportJob(requestedBy, patientID int64) (int64, error) {
	res, err := s.db.Exec(`INSERT INTO export_jobs (requested_by, patient_id, status, created_at) VALUES (?, ?, 'queued', ?)`, requestedBy, patientID, time.Now().Format("2006-01-02 15:04:05"))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) GetExportJob(jobID int64) (ExportJob, error) {
	var j ExportJob
	err := s.db.QueryRow(`SELECT id, requested_by, patient_id, status, file_path, created_at FROM export_jobs WHERE id = ?`, jobID).Scan(&j.ID, &j.RequestedBy, &j.PatientID, &j.Status, &j.FilePath, &j.CreatedAt)
	return j, err
}

func (s *Store) GetExportJobForUser(jobID, userID int64) (ExportJob, error) {
	var j ExportJob
	err := s.db.QueryRow(`SELECT id, requested_by, patient_id, status, file_path, created_at FROM export_jobs WHERE id = ? AND requested_by = ?`, jobID, userID).Scan(&j.ID, &j.RequestedBy, &j.PatientID, &j.Status, &j.FilePath, &j.CreatedAt)
	return j, err
}

func (s *Store) ListExportJobs(userID int64) ([]ExportJob, error) {
	rows, err := s.db.Query(`SELECT id, requested_by, patient_id, status, file_path, created_at FROM export_jobs WHERE requested_by = ? ORDER BY id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ExportJob{}
	for rows.Next() {
		var j ExportJob
		if err := rows.Scan(&j.ID, &j.RequestedBy, &j.PatientID, &j.Status, &j.FilePath, &j.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, j)
	}
	return items, rows.Err()
}

func (s *Store) FinishExportJob(jobID int64, status, filePath string) error {
	_, err := s.db.Exec(`UPDATE export_jobs SET status = ?, file_path = ? WHERE id = ?`, status, filePath, jobID)
	return err
}
