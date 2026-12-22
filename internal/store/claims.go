package store

type ClaimSummary struct {
	ID          int64   `json:"id"`
	PatientName string  `json:"patientName"`
	Provider    string  `json:"provider"`
	ServiceDate string  `json:"serviceDate"`
	Amount      float64 `json:"amount"`
}

type Claim struct {
	ID              int64   `json:"id"`
	PatientID       int64   `json:"patientId"`
	PatientName     string  `json:"patientName"`
	InsuranceNumber string  `json:"insuranceNumber"`
	Provider        string  `json:"provider"`
	ServiceDate     string  `json:"serviceDate"`
	Amount          float64 `json:"amount"`
	Status          string  `json:"status"`
	DecisionNote    string  `json:"decisionNote"`
}

func (s *Store) ListClaimsForUser(userID int64) ([]ClaimSummary, error) {
	rows, err := s.db.Query(`SELECT c.id, p.full_name, c.provider, c.service_date, c.amount
		FROM insurance_claims c JOIN patients p ON p.id = c.patient_id
		WHERE `+visibleTo+` ORDER BY c.service_date DESC`, userID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ClaimSummary{}
	for rows.Next() {
		var c ClaimSummary
		if err := rows.Scan(&c.ID, &c.PatientName, &c.Provider, &c.ServiceDate, &c.Amount); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func (s *Store) GetClaim(claimID int64) (Claim, error) {
	var c Claim
	err := s.db.QueryRow(`SELECT c.id, c.patient_id, p.full_name, p.insurance_number, c.provider, c.service_date, c.amount, c.status, c.decision_note
		FROM insurance_claims c JOIN patients p ON p.id = c.patient_id
		WHERE c.id = ?`, claimID).Scan(&c.ID, &c.PatientID, &c.PatientName, &c.InsuranceNumber, &c.Provider, &c.ServiceDate, &c.Amount, &c.Status, &c.DecisionNote)
	return c, err
}
