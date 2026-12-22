package store

type Prescription struct {
	ID              int64  `json:"id"`
	PatientID       int64  `json:"patientId"`
	Medication      string `json:"medication"`
	Dosage          string `json:"dosage"`
	RefillsLeft     int    `json:"refillsLeft"`
	RefillRequested bool   `json:"refillRequested"`
	Status          string `json:"status"`
}

func (s *Store) ListPrescriptions(patientID int64) ([]Prescription, error) {
	rows, err := s.db.Query(`SELECT id, patient_id, medication, dosage, refills_left, refill_requested, status FROM prescriptions WHERE patient_id = ? ORDER BY id`, patientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Prescription{}
	for rows.Next() {
		var p Prescription
		if err := rows.Scan(&p.ID, &p.PatientID, &p.Medication, &p.Dosage, &p.RefillsLeft, &p.RefillRequested, &p.Status); err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func (s *Store) RequestRefill(prescriptionID int64) (bool, error) {
	res, err := s.db.Exec(`UPDATE prescriptions SET refill_requested = 1, status = 'refill requested' WHERE id = ? AND refills_left > 0`, prescriptionID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
