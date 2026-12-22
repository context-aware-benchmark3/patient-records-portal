package store

type User struct {
	ID           int64  `json:"id"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
	FullName     string `json:"fullName"`
	Role         string `json:"role"`
}

func (s *Store) FindUserByEmail(email string) (User, error) {
	var u User
	err := s.db.QueryRow(`SELECT id, email, password_hash, full_name, role FROM users WHERE email = ?`, email).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FullName, &u.Role)
	return u, err
}
