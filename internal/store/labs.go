package store

type LabResult struct {
	ID             int64
	PatientID      int64
	PatientName    string
	TestName       string
	ResultValue    string
	Unit           string
	ReferenceRange string
	Flag           string
	CollectedAt    string
}

func (s *Store) ListLabResultsForUser(userID int64) ([]LabResult, error) {
	rows, err := s.db.Query(`SELECT l.id, l.patient_id, p.full_name, l.test_name, l.result_value, l.unit, l.reference_range, l.flag, l.collected_at
		FROM lab_results l JOIN patients p ON p.id = l.patient_id
		WHERE `+visibleTo+` ORDER BY l.collected_at DESC, l.id`, userID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []LabResult{}
	for rows.Next() {
		var l LabResult
		if err := rows.Scan(&l.ID, &l.PatientID, &l.PatientName, &l.TestName, &l.ResultValue, &l.Unit, &l.ReferenceRange, &l.Flag, &l.CollectedAt); err != nil {
			return nil, err
		}
		items = append(items, l)
	}
	return items, rows.Err()
}

func (s *Store) GetLabResult(labID int64) (LabResult, error) {
	var l LabResult
	err := s.db.QueryRow(`SELECT l.id, l.patient_id, p.full_name, l.test_name, l.result_value, l.unit, l.reference_range, l.flag, l.collected_at
		FROM lab_results l JOIN patients p ON p.id = l.patient_id
		WHERE l.id = ?`, labID).Scan(&l.ID, &l.PatientID, &l.PatientName, &l.TestName, &l.ResultValue, &l.Unit, &l.ReferenceRange, &l.Flag, &l.CollectedAt)
	return l, err
}
