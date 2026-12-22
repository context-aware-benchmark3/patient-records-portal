package web

import (
	"patient-records-portal/internal/claims"
	"patient-records-portal/internal/export"
	"patient-records-portal/internal/store"

	"github.com/gin-gonic/gin"
	"github.com/graphql-go/graphql"
)

type Server struct {
	store    *store.Store
	exports  *export.Queue
	claims   *claims.Client
	sessions *sessionStore
	hub      *chatHub
	schema   graphql.Schema
	router   *gin.Engine
}

func NewServer(st *store.Store, q *export.Queue, cl *claims.Client) (*Server, error) {
	gin.SetMode(gin.ReleaseMode)
	s := &Server{
		store:    st,
		exports:  q,
		claims:   cl,
		sessions: newSessionStore(),
		hub:      newChatHub(),
		router:   gin.New(),
	}
	schema, err := s.buildSchema()
	if err != nil {
		return nil, err
	}
	s.schema = schema
	s.routes()
	return s, nil
}

func (s *Server) Run(addr string) error {
	return s.router.Run(addr)
}

func (s *Server) routes() {
	r := s.router
	r.Use(gin.Logger(), gin.Recovery())

	r.Static("/assets", "public/assets")
	pages := map[string]string{
		"/":              "login.html",
		"/login":         "login.html",
		"/dashboard":     "dashboard.html",
		"/records/view":  "record.html",
		"/prescriptions": "prescriptions.html",
		"/appointments":  "appointments.html",
		"/lab-results":   "labs.html",
		"/documents":     "documents.html",
		"/consultations": "consultations.html",
		"/claims":        "claims.html",
		"/exports":       "exports.html",
		"/profile":       "profile.html",
	}
	for route, file := range pages {
		r.StaticFile(route, "public/"+file)
	}

	r.POST("/api/login", s.login)
	r.POST("/api/logout", s.logout)

	api := r.Group("/api", s.requireSession)
	api.GET("/me", s.me)
	api.GET("/patients", s.listPatients)
	api.GET("/profile/active", s.activeProfile)
	api.GET("/records", s.listRecords)
	api.GET("/records/:recordId", s.getRecord)
	api.GET("/records/:recordId/notes", s.listNotes)
	api.POST("/records/:recordId/notes", s.addNote)
	api.GET("/records/:recordId/notes/:noteId", s.getNote)
	api.GET("/prescriptions", s.listPrescriptions)
	api.POST("/prescriptions/refills", s.requestRefills)
	api.GET("/appointments", s.listAppointments)
	api.POST("/appointments/:appointmentId/cancel", s.cancelAppointment)
	api.GET("/documents", s.listDocuments)
	api.GET("/documents/:documentId/download", s.downloadDocument)
	api.GET("/consultations", s.listConsultations)
	api.GET("/consultations/socket", s.consultationSocket)
	api.GET("/claims", s.listClaims)
	api.GET("/claims/:claimId", s.claimStatus)
	api.GET("/exports", s.listExports)
	api.POST("/exports", s.requestExport)
	api.GET("/exports/:jobId/download", s.downloadExport)
	api.POST("/graphql", s.graphqlHandler)
}
