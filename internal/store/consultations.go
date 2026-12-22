package store

import "time"

type Consultation struct {
	ID          int64  `json:"id"`
	PatientID   int64  `json:"patientId"`
	PatientName string `json:"patientName"`
	DoctorName  string `json:"doctorName"`
	Topic       string `json:"topic"`
	Status      string `json:"status"`
}

type Message struct {
	ID             int64  `json:"id"`
	ConsultationID int64  `json:"consultationId"`
	SenderID       int64  `json:"senderId"`
	SenderName     string `json:"senderName"`
	Body           string `json:"body"`
	SentAt         string `json:"sentAt"`
}

func (s *Store) ListConsultationsForUser(userID int64) ([]Consultation, error) {
	rows, err := s.db.Query(`SELECT c.id, c.patient_id, p.full_name, u.full_name, c.topic, c.status
		FROM consultations c JOIN patients p ON p.id = c.patient_id JOIN users u ON u.id = c.doctor_id
		WHERE `+visibleTo+` ORDER BY c.id`, userID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Consultation{}
	for rows.Next() {
		var c Consultation
		if err := rows.Scan(&c.ID, &c.PatientID, &c.PatientName, &c.DoctorName, &c.Topic, &c.Status); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func (s *Store) MessagesForConsultation(consultationID int64) ([]Message, error) {
	rows, err := s.db.Query(`SELECT id, consultation_id, sender_id, sender_name, body, sent_at FROM consultation_messages WHERE consultation_id = ? ORDER BY id`, consultationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Message{}
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.ConsultationID, &m.SenderID, &m.SenderName, &m.Body, &m.SentAt); err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

func (s *Store) AddMessage(consultationID, senderID int64, senderName, body string) (Message, error) {
	m := Message{ConsultationID: consultationID, SenderID: senderID, SenderName: senderName, Body: body, SentAt: time.Now().Format("2006-01-02 15:04")}
	res, err := s.db.Exec(`INSERT INTO consultation_messages (consultation_id, sender_id, sender_name, body, sent_at) VALUES (?, ?, ?, ?, ?)`, m.ConsultationID, m.SenderID, m.SenderName, m.Body, m.SentAt)
	if err != nil {
		return m, err
	}
	m.ID, err = res.LastInsertId()
	return m, err
}
