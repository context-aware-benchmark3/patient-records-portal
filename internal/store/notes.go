package store

import "time"

type NoteSummary struct {
	ID         int64  `json:"id"`
	AuthorName string `json:"authorName"`
	CreatedAt  string `json:"createdAt"`
}

type Note struct {
	ID         int64  `json:"id"`
	RecordID   int64  `json:"recordId"`
	AuthorName string `json:"authorName"`
	Body       string `json:"body"`
	CreatedAt  string `json:"createdAt"`
}

func (s *Store) ListNotes(recordID int64) ([]NoteSummary, error) {
	rows, err := s.db.Query(`SELECT n.id, u.full_name, n.created_at FROM clinical_notes n JOIN users u ON u.id = n.author_id WHERE n.record_id = ? ORDER BY n.id`, recordID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []NoteSummary{}
	for rows.Next() {
		var n NoteSummary
		if err := rows.Scan(&n.ID, &n.AuthorName, &n.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, n)
	}
	return items, rows.Err()
}

func (s *Store) GetNote(noteID int64) (Note, error) {
	var n Note
	err := s.db.QueryRow(`SELECT n.id, n.record_id, u.full_name, n.body, n.created_at FROM clinical_notes n JOIN users u ON u.id = n.author_id WHERE n.id = ?`, noteID).Scan(&n.ID, &n.RecordID, &n.AuthorName, &n.Body, &n.CreatedAt)
	return n, err
}

func (s *Store) AddNote(recordID, authorID int64, body string) (int64, error) {
	res, err := s.db.Exec(`INSERT INTO clinical_notes (record_id, author_id, body, created_at) VALUES (?, ?, ?, ?)`, recordID, authorID, body, time.Now().Format("2006-01-02"))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}
