package store

type Record struct {
	ID          int64  `json:"id"`
	PatientID   int64  `json:"patientId"`
	PatientName string `json:"patientName"`
	DoctorName  string `json:"doctorName"`
	Title       string `json:"title"`
	Diagnosis   string `json:"diagnosis"`
	Summary     string `json:"summary"`
	CreatedAt   string `json:"createdAt"`
}

func (s *Store) ListRecordsForUser(userID int64) ([]Record, error) {
	rows, err := s.db.Query(`SELECT r.id, r.patient_id, p.full_name, u.full_name, r.title, r.diagnosis, r.summary, r.created_at
		FROM medical_records r JOIN patients p ON p.id = r.patient_id JOIN users u ON u.id = r.doctor_id
		WHERE `+visibleTo+` ORDER BY r.created_at DESC`, userID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Record{}
	for rows.Next() {
		var r Record
		if err := rows.Scan(&r.ID, &r.PatientID, &r.PatientName, &r.DoctorName, &r.Title, &r.Diagnosis, &r.Summary, &r.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, r)
	}
	return items, rows.Err()
}

func (s *Store) GetRecord(recordID int64) (Record, error) {
	var r Record
	err := s.db.QueryRow(`SELECT r.id, r.patient_id, p.full_name, u.full_name, r.title, r.diagnosis, r.summary, r.created_at
		FROM medical_records r JOIN patients p ON p.id = r.patient_id JOIN users u ON u.id = r.doctor_id
		WHERE r.id = ?`, recordID).Scan(&r.ID, &r.PatientID, &r.PatientName, &r.DoctorName, &r.Title, &r.Diagnosis, &r.Summary, &r.CreatedAt)
	return r, err
}

func (s *Store) RecordVisibleTo(recordID, userID int64) bool {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM medical_records r JOIN patients p ON p.id = r.patient_id
		WHERE r.id = ? AND `+visibleTo, recordID, userID, userID, userID).Scan(&n)
	return err == nil && n > 0
}
