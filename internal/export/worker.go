package export

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"

	"patient-records-portal/internal/store"
)

type Queue struct {
	st   *store.Store
	dir  string
	jobs chan int64
}

func NewQueue(st *store.Store, dir string) *Queue {
	return &Queue{st: st, dir: dir, jobs: make(chan int64, 64)}
}

func (q *Queue) Enqueue(jobID int64) {
	q.jobs <- jobID
}

func (q *Queue) Run() {
	if err := os.MkdirAll(q.dir, 0o755); err != nil {
		log.Printf("export directory unavailable: %v", err)
		return
	}
	for jobID := range q.jobs {
		if err := q.process(jobID); err != nil {
			log.Printf("export job %d failed: %v", jobID, err)
			_ = q.st.FinishExportJob(jobID, "failed", "")
		}
	}
}

func (q *Queue) process(jobID int64) error {
	job, err := q.st.GetExportJob(jobID)
	if err != nil {
		return err
	}
	rows, err := q.st.DB().Query(`SELECT r.id, p.full_name, p.date_of_birth, r.title, r.diagnosis, r.summary, r.created_at
		FROM medical_records r JOIN patients p ON p.id = r.patient_id
		WHERE r.patient_id = ? ORDER BY r.created_at`, job.PatientID)
	if err != nil {
		return err
	}
	defer rows.Close()

	path := filepath.Join(q.dir, fmt.Sprintf("medical-history-%d.csv", job.ID))
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	if err := w.Write([]string{"record_id", "patient", "date_of_birth", "title", "diagnosis", "summary", "recorded_on"}); err != nil {
		return err
	}
	for rows.Next() {
		var id int64
		var patient, dob, title, diagnosis, summary, created string
		if err := rows.Scan(&id, &patient, &dob, &title, &diagnosis, &summary, &created); err != nil {
			return err
		}
		if err := w.Write([]string{strconv.FormatInt(id, 10), patient, dob, title, diagnosis, summary, created}); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return err
	}
	return q.st.FinishExportJob(job.ID, "ready", path)
}
