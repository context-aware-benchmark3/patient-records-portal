package store

type Appointment struct {
	ID          int64  `json:"id"`
	PatientID   int64  `json:"patientId"`
	PatientName string `json:"patientName"`
	DoctorName  string `json:"doctorName"`
	ScheduledAt string `json:"scheduledAt"`
	Location    string `json:"location"`
	Reason      string `json:"reason"`
	Status      string `json:"status"`
}

func (s *Store) ListAppointmentsForUser(userID int64) ([]Appointment, error) {
	rows, err := s.db.Query(`SELECT a.id, a.patient_id, p.full_name, u.full_name, a.scheduled_at, a.location, a.reason, a.status
		FROM appointments a JOIN patients p ON p.id = a.patient_id JOIN users u ON u.id = a.doctor_id
		WHERE `+visibleTo+` ORDER BY a.scheduled_at`, userID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Appointment{}
	for rows.Next() {
		var a Appointment
		if err := rows.Scan(&a.ID, &a.PatientID, &a.PatientName, &a.DoctorName, &a.ScheduledAt, &a.Location, &a.Reason, &a.Status); err != nil {
			return nil, err
		}
		items = append(items, a)
	}
	return items, rows.Err()
}

func (s *Store) GetAppointment(appointmentID int64) (Appointment, error) {
	var a Appointment
	err := s.db.QueryRow(`SELECT a.id, a.patient_id, p.full_name, u.full_name, a.scheduled_at, a.location, a.reason, a.status
		FROM appointments a JOIN patients p ON p.id = a.patient_id JOIN users u ON u.id = a.doctor_id
		WHERE a.id = ?`, appointmentID).Scan(&a.ID, &a.PatientID, &a.PatientName, &a.DoctorName, &a.ScheduledAt, &a.Location, &a.Reason, &a.Status)
	return a, err
}

func (s *Store) SetAppointmentStatus(appointmentID int64, status string) error {
	_, err := s.db.Exec(`UPDATE appointments SET status = ? WHERE id = ?`, status, appointmentID)
	return err
}
