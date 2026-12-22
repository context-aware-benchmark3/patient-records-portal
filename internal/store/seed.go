package store

import (
	"os"
	"path/filepath"

	"golang.org/x/crypto/bcrypt"
)

type seedUser struct {
	id       int64
	email    string
	password string
	name     string
	role     string
}

type seedDocument struct {
	id        int64
	patientID int64
	title     string
	filename  string
	uploaded  string
	content   string
}

func (s *Store) Seed(documentDir string) error {
	users := []seedUser{
		{1, "laura.mendes@riverside-health.example", "Laura#2024", "Laura Mendes", "patient"},
		{2, "daniel.okafor@riverside-health.example", "Daniel#2024", "Daniel Okafor", "patient"},
		{3, "sofia.ramos@riverside-health.example", "Ramos#2024", "Dr. Sofia Ramos", "doctor"},
		{4, "marcus.hale@riverside-health.example", "Hale#2024", "Dr. Marcus Hale", "doctor"},
	}
	for _, u := range users {
		hash, err := bcrypt.GenerateFromPassword([]byte(u.password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		if _, err := s.db.Exec(`INSERT INTO users (id, email, password_hash, full_name, role) VALUES (?, ?, ?, ?, ?)`, u.id, u.email, string(hash), u.name, u.role); err != nil {
			return err
		}
	}

	statements := []string{
		`INSERT INTO patients (id, user_id, guardian_id, full_name, date_of_birth, insurance_number, blood_type, allergies, emergency_contact) VALUES
			(1, 1, NULL, 'Laura Mendes', '1987-03-14', 'RHP-448120-07', 'A+', 'Penicillin', 'Rui Mendes, +351 912 400 118'),
			(2, 2, NULL, 'Daniel Okafor', '1979-11-02', 'RHP-551907-02', 'O-', 'None recorded', 'Grace Okafor, +351 936 220 471'),
			(3, NULL, 1, 'Tomas Mendes', '2016-06-21', 'RHP-448121-07', 'B+', 'Peanuts, tree nuts', 'Laura Mendes, +351 912 400 117')`,
		`INSERT INTO doctor_patients (doctor_id, patient_id) VALUES (3, 1), (3, 3), (4, 2)`,
		`INSERT INTO medical_records (id, patient_id, doctor_id, title, diagnosis, summary, created_at) VALUES
			(101, 1, 3, 'Annual physical', 'Iron-deficiency anaemia', 'Fatigue for three months. Ferritin low. Oral iron started, recheck bloods in eight weeks.', '2026-09-18'),
			(102, 1, 3, 'Migraine follow-up', 'Chronic migraine without aura', 'Eight to ten headache days per month. Sumatriptan effective. Headache diary requested.', '2026-11-05'),
			(103, 3, 3, 'Paediatric asthma review', 'Intermittent asthma', 'Night cough twice weekly in autumn. Reliever technique reviewed with guardian.', '2026-10-22'),
			(104, 2, 4, 'Cardiology consultation', 'Stage 1 hypertension', 'Clinic readings 148/94. Amlodipine started. Home monitoring twice daily for two weeks.', '2026-09-30'),
			(105, 2, 4, 'Sleep study results', 'Moderate obstructive sleep apnoea', 'AHI 22 events per hour. Referred for CPAP titration.', '2026-11-12')`,
		`INSERT INTO clinical_notes (id, record_id, author_id, body, created_at) VALUES
			(301, 101, 3, 'Ferritin 9 ng/mL. Discussed dietary iron sources. Screen for coeliac disease if no response.', '2026-09-18'),
			(302, 102, 3, 'Triggers reported: sleep loss and skipped meals. Consider topiramate if frequency rises.', '2026-11-05'),
			(303, 103, 3, 'Guardian reports good adherence. Spacer replaced. Review again before winter.', '2026-10-22'),
			(304, 104, 4, 'Family history of stroke (father). Patient drinks 14 units per week, advised to reduce.', '2026-09-30'),
			(305, 105, 4, 'Commercial driver. Advised not to drive when drowsy until CPAP is established.', '2026-11-12')`,
		`INSERT INTO prescriptions (id, patient_id, medication, dosage, refills_left, refill_requested, status) VALUES
			(201, 1, 'Ferrous sulfate 325 mg', '1 tablet daily with orange juice', 2, 0, 'active'),
			(202, 1, 'Sumatriptan 50 mg', '1 tablet at onset, max 2 per day', 3, 0, 'active'),
			(203, 3, 'Salbutamol 100 mcg inhaler', '2 puffs as needed via spacer', 1, 0, 'active'),
			(204, 2, 'Amlodipine 5 mg', '1 tablet every morning', 3, 0, 'active'),
			(205, 2, 'Atorvastatin 20 mg', '1 tablet at night', 2, 0, 'active')`,
		`INSERT INTO appointments (id, patient_id, doctor_id, scheduled_at, location, reason, status) VALUES
			(401, 1, 3, '2027-01-12 09:30', 'Riverside Clinic, Room 4', 'Blood work review', 'scheduled'),
			(402, 3, 3, '2027-01-20 16:00', 'Riverside Clinic, Room 2', 'Asthma check before school term', 'scheduled'),
			(403, 2, 4, '2027-01-15 11:00', 'Heart Centre, Suite B', 'Blood pressure follow-up', 'scheduled'),
			(404, 2, 4, '2027-02-03 08:15', 'Sleep Unit, Level 3', 'CPAP mask fitting', 'scheduled')`,
		`INSERT INTO lab_results (id, patient_id, test_name, result_value, unit, reference_range, flag, collected_at) VALUES
			(501, 1, 'Ferritin', '9', 'ng/mL', '15 - 150', 'Low', '2026-09-16'),
			(502, 1, 'Haemoglobin', '10.8', 'g/dL', '12.0 - 15.5', 'Low', '2026-09-16'),
			(503, 2, 'LDL cholesterol', '172', 'mg/dL', '< 116', 'High', '2026-09-27'),
			(504, 2, 'HbA1c', '6.1', '%', '< 5.7', 'High', '2026-09-27'),
			(505, 3, 'Total IgE', '410', 'kU/L', '< 200', 'High', '2026-10-20')`,
		`INSERT INTO consultations (id, patient_id, doctor_id, topic, status) VALUES
			(701, 1, 3, 'Migraine medication side effects', 'open'),
			(702, 2, 4, 'Home blood pressure readings', 'open')`,
		`INSERT INTO consultation_messages (consultation_id, sender_id, sender_name, body, sent_at) VALUES
			(701, 1, 'Laura Mendes', 'I get chest tightness about 20 minutes after taking sumatriptan. Is that expected?', '2026-12-10 08:12'),
			(701, 3, 'Dr. Sofia Ramos', 'It is a known effect and usually passes within an hour. Tell me if it lasts longer or comes with shortness of breath.', '2026-12-10 09:40'),
			(702, 2, 'Daniel Okafor', 'Morning readings this week: 141/90, 138/88, 144/92. Evenings are lower.', '2026-12-11 07:55'),
			(702, 4, 'Dr. Marcus Hale', 'Thanks. Keep logging for one more week, then we will review the dose.', '2026-12-11 12:20')`,
		`INSERT INTO insurance_claims (id, patient_id, provider, service_date, amount, status, decision_note) VALUES
			(801, 1, 'Atlantic Mutual Health', '2026-09-18', 240.00, 'approved', 'Paid to member account ending 4471 on 2026-10-02.'),
			(802, 1, 'Atlantic Mutual Health', '2026-11-05', 180.00, 'in review', 'Neurology consultation pending clinical code check.'),
			(803, 2, 'Northwind Health Insurance', '2026-11-12', 1180.00, 'denied', 'Sleep study requires prior authorisation. Diagnosis code G47.33 submitted without referral.')`,
	}
	for _, stmt := range statements {
		if _, err := s.db.Exec(stmt); err != nil {
			return err
		}
	}

	if err := os.MkdirAll(documentDir, 0o755); err != nil {
		return err
	}
	documents := []seedDocument{
		{601, 1, "Haematology referral", "haematology-referral-601.txt", "2026-09-19", "Riverside Health Partners\nReferral: Haematology\nPatient: Laura Mendes (DOB 1987-03-14)\nReason: persistent iron-deficiency anaemia, ferritin 9 ng/mL, Hb 10.8 g/dL.\nReferring clinician: Dr. Sofia Ramos\n"},
		{602, 1, "MRI brain report", "mri-brain-report-602.txt", "2026-11-08", "Riverside Imaging\nMRI brain without contrast\nPatient: Laura Mendes\nFindings: no intracranial lesion. Two small non-specific white matter foci.\nImpression: consistent with migraine history.\n"},
		{603, 2, "Cardiology letter", "cardiology-letter-603.txt", "2026-10-01", "Riverside Heart Centre\nPatient: Daniel Okafor (DOB 1979-11-02)\nDiagnosis: stage 1 hypertension. Family history of stroke.\nPlan: amlodipine 5 mg, home monitoring, review in six weeks.\n"},
		{604, 2, "Polysomnography report", "polysomnography-604.txt", "2026-11-13", "Riverside Sleep Unit\nPatient: Daniel Okafor\nAHI: 22 events/hour, lowest SpO2 84%.\nConclusion: moderate obstructive sleep apnoea. Driving advice given.\n"},
		{605, 3, "School asthma plan", "asthma-plan-605.txt", "2026-10-23", "Riverside Health Partners\nAsthma action plan\nPatient: Tomas Mendes (DOB 2016-06-21)\nReliever: salbutamol 2 puffs via spacer. Allergies: peanuts, tree nuts.\n"},
	}
	for _, d := range documents {
		path := filepath.Join(documentDir, d.filename)
		if err := os.WriteFile(path, []byte(d.content), 0o644); err != nil {
			return err
		}
		if _, err := s.db.Exec(`INSERT INTO documents (id, patient_id, title, filename, stored_path, uploaded_at) VALUES (?, ?, ?, ?, ?, ?)`, d.id, d.patientID, d.title, d.filename, path, d.uploaded); err != nil {
			return err
		}
	}
	return nil
}
