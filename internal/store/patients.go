package store

type PatientSummary struct {
	ID           int64  `json:"id"`
	FullName     string `json:"fullName"`
	Relationship string `json:"relationship"`
}

type PatientProfile struct {
	ID               int64  `json:"id"`
	FullName         string `json:"fullName"`
	DateOfBirth      string `json:"dateOfBirth"`
	InsuranceNumber  string `json:"insuranceNumber"`
	BloodType        string `json:"bloodType"`
	Allergies        string `json:"allergies"`
	EmergencyContact string `json:"emergencyContact"`
}

func (s *Store) ListAccessiblePatients(userID int64) ([]PatientSummary, error) {
	rows, err := s.db.Query(`SELECT p.id, p.full_name,
		CASE WHEN p.user_id = ? THEN 'self' WHEN p.guardian_id = ? THEN 'dependent' ELSE 'assigned patient' END
		FROM patients p WHERE `+visibleTo+` ORDER BY p.id`, userID, userID, userID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []PatientSummary{}
	for rows.Next() {
		var p PatientSummary
		if err := rows.Scan(&p.ID, &p.FullName, &p.Relationship); err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func (s *Store) OwnPatientID(userID int64) (int64, error) {
	var id int64
	err := s.db.QueryRow(`SELECT id FROM patients WHERE user_id = ?`, userID).Scan(&id)
	return id, err
}

func (s *Store) GetPatientProfile(patientID int64) (PatientProfile, error) {
	var p PatientProfile
	err := s.db.QueryRow(`SELECT id, full_name, date_of_birth, insurance_number, blood_type, allergies, emergency_contact FROM patients WHERE id = ?`, patientID).Scan(&p.ID, &p.FullName, &p.DateOfBirth, &p.InsuranceNumber, &p.BloodType, &p.Allergies, &p.EmergencyContact)
	return p, err
}
