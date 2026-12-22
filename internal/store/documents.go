package store

type Document struct {
	ID          int64  `json:"id"`
	PatientID   int64  `json:"patientId"`
	PatientName string `json:"patientName"`
	Title       string `json:"title"`
	Filename    string `json:"filename"`
	StoredPath  string `json:"-"`
	UploadedAt  string `json:"uploadedAt"`
}

func (s *Store) ListDocumentsForUser(userID int64) ([]Document, error) {
	rows, err := s.db.Query(`SELECT d.id, d.patient_id, p.full_name, d.title, d.filename, d.stored_path, d.uploaded_at
		FROM documents d JOIN patients p ON p.id = d.patient_id
		WHERE `+visibleTo+` ORDER BY d.uploaded_at DESC`, userID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Document{}
	for rows.Next() {
		var d Document
		if err := rows.Scan(&d.ID, &d.PatientID, &d.PatientName, &d.Title, &d.Filename, &d.StoredPath, &d.UploadedAt); err != nil {
			return nil, err
		}
		items = append(items, d)
	}
	return items, rows.Err()
}

func (s *Store) GetDocument(documentID int64) (Document, error) {
	var d Document
	err := s.db.QueryRow(`SELECT d.id, d.patient_id, p.full_name, d.title, d.filename, d.stored_path, d.uploaded_at
		FROM documents d JOIN patients p ON p.id = d.patient_id
		WHERE d.id = ?`, documentID).Scan(&d.ID, &d.PatientID, &d.PatientName, &d.Title, &d.Filename, &d.StoredPath, &d.UploadedAt)
	return d, err
}
