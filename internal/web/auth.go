package web

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const sessionCookie = "rhp_session"

type session struct {
	UserID int64
	Role   string
	Name   string
}

type sessionStore struct {
	mu    sync.RWMutex
	items map[string]session
}

func newSessionStore() *sessionStore {
	return &sessionStore{items: map[string]session{}}
}

func (ss *sessionStore) put(token string, s session) {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	ss.items[token] = s
}

func (ss *sessionStore) get(token string) (session, bool) {
	ss.mu.RLock()
	defer ss.mu.RUnlock()
	s, ok := ss.items[token]
	return s, ok
}

func (ss *sessionStore) remove(token string) {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	delete(ss.items, token)
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

type loginRequest struct {
	Email    string `json:"email" form:"email"`
	Password string `json:"password" form:"password"`
}

func (s *Server) login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBind(&req); err != nil || req.Email == "" || req.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email and password are required"})
		return
	}
	user, err := s.store.FindUserByEmail(strings.ToLower(strings.TrimSpace(req.Email)))
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}
	token, err := newToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Sign-in unavailable"})
		return
	}
	s.sessions.put(token, session{UserID: user.ID, Role: user.Role, Name: user.FullName})
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookie, token, 8*3600, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"id": user.ID, "fullName": user.FullName, "role": user.Role})
}

func (s *Server) logout(c *gin.Context) {
	if token, err := c.Cookie(sessionCookie); err == nil {
		s.sessions.remove(token)
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookie, "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"status": "signed out"})
}

func (s *Server) requireSession(c *gin.Context) {
	token, err := c.Cookie(sessionCookie)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Sign in required"})
		return
	}
	sess, ok := s.sessions.get(token)
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Session expired"})
		return
	}
	c.Set("uid", sess.UserID)
	c.Set("role", sess.Role)
	c.Set("name", sess.Name)
	c.Next()
}

func currentUser(c *gin.Context) int64 {
	return c.GetInt64("uid")
}

func (s *Server) me(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"id": currentUser(c), "fullName": c.GetString("name"), "role": c.GetString("role")})
}
