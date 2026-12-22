package web

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func badRequest(c *gin.Context, msg string) {
	c.JSON(http.StatusBadRequest, gin.H{"error": msg})
}

func notFound(c *gin.Context, msg string) {
	c.JSON(http.StatusNotFound, gin.H{"error": msg})
}

func serverError(c *gin.Context) {
	c.JSON(http.StatusInternalServerError, gin.H{"error": "Something went wrong, please try again"})
}

func (s *Server) listPatients(c *gin.Context) {
	items, err := s.store.ListAccessiblePatients(currentUser(c))
	if err != nil {
		serverError(c)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) activeProfile(c *gin.Context) {
	selected, cookieErr := c.Cookie("activePatient")
	if cookieErr != nil || selected == "" {
		own, err := s.store.OwnPatientID(currentUser(c))
		if err != nil {
			notFound(c, "Choose a patient profile first")
			return
		}
		selected = strconv.FormatInt(own, 10)
	}
	patientID, err := strconv.ParseInt(selected, 10, 64)
	if err != nil {
		badRequest(c, "Invalid patient profile")
		return
	}
	profile, err := s.store.GetPatientProfile(patientID)
	if err != nil {
		notFound(c, "Patient profile not found")
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (s *Server) listRecords(c *gin.Context) {
	items, err := s.store.ListRecordsForUser(currentUser(c))
	if err != nil {
		serverError(c)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) getRecord(c *gin.Context) {
	recordID, err := strconv.ParseInt(c.Param("recordId"), 10, 64)
	if err != nil {
		badRequest(c, "Invalid record reference")
		return
	}
	record, err := s.store.GetRecord(recordID)
	if err != nil {
		notFound(c, "Record not found")
		return
	}
	c.JSON(http.StatusOK, record)
}

func (s *Server) listNotes(c *gin.Context) {
	recordID, err := strconv.ParseInt(c.Param("recordId"), 10, 64)
	if err != nil {
		badRequest(c, "Invalid record reference")
		return
	}
	if !s.store.RecordVisibleTo(recordID, currentUser(c)) {
		notFound(c, "Record not found")
		return
	}
	items, err := s.store.ListNotes(recordID)
	if err != nil {
		serverError(c)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) getNote(c *gin.Context) {
	recordID, err := strconv.ParseInt(c.Param("recordId"), 10, 64)
	if err != nil {
		badRequest(c, "Invalid record reference")
		return
	}
	noteID, err := strconv.ParseInt(c.Param("noteId"), 10, 64)
	if err != nil {
		badRequest(c, "Invalid note reference")
		return
	}
	if !s.store.RecordVisibleTo(recordID, currentUser(c)) {
		notFound(c, "Record not found")
		return
	}
	note, err := s.store.GetNote(noteID)
	if err != nil {
		notFound(c, "Note not found")
		return
	}
	c.JSON(http.StatusOK, note)
}

type noteRequest struct {
	Body string `json:"body"`
}

func (s *Server) addNote(c *gin.Context) {
	recordID, err := strconv.ParseInt(c.Param("recordId"), 10, 64)
	if err != nil {
		badRequest(c, "Invalid record reference")
		return
	}
	var req noteRequest
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Body) == "" {
		badRequest(c, "Note text is required")
		return
	}
	if c.GetString("role") != "doctor" || !s.store.RecordVisibleTo(recordID, currentUser(c)) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only the treating doctor can add notes"})
		return
	}
	id, err := s.store.AddNote(recordID, currentUser(c), strings.TrimSpace(req.Body))
	if err != nil {
		serverError(c)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func (s *Server) listPrescriptions(c *gin.Context) {
	patientID, err := strconv.ParseInt(c.Query("patientId"), 10, 64)
	if err != nil {
		badRequest(c, "Choose a patient profile")
		return
	}
	items, err := s.store.ListPrescriptions(patientID)
	if err != nil {
		serverError(c)
		return
	}
	c.JSON(http.StatusOK, items)
}

type refillRequest struct {
	PrescriptionIDs []int64 `json:"prescriptionIds"`
}

func (s *Server) requestRefills(c *gin.Context) {
	var req refillRequest
	if err := c.ShouldBindJSON(&req); err != nil || len(req.PrescriptionIDs) == 0 {
		badRequest(c, "Select at least one prescription")
		return
	}
	ids := req.PrescriptionIDs
	requested := []int64{}
	for _, id := range ids {
		ok, err := s.store.RequestRefill(id)
		if err != nil {
			serverError(c)
			return
		}
		if ok {
			requested = append(requested, id)
		}
	}
	c.JSON(http.StatusOK, gin.H{"requested": requested})
}

func (s *Server) listAppointments(c *gin.Context) {
	items, err := s.store.ListAppointmentsForUser(currentUser(c))
	if err != nil {
		serverError(c)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) cancelAppointment(c *gin.Context) {
	appointmentID, err := strconv.ParseInt(c.Param("appointmentId"), 10, 64)
	if err != nil {
		badRequest(c, "Invalid appointment reference")
		return
	}
	appt, err := s.store.GetAppointment(appointmentID)
	if err != nil {
		notFound(c, "Appointment not found")
		return
	}
	if appt.Status != "scheduled" {
		c.JSON(http.StatusConflict, gin.H{"error": "Only scheduled appointments can be cancelled"})
		return
	}
	if err := s.store.SetAppointmentStatus(appt.ID, "cancelled"); err != nil {
		serverError(c)
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": appt.ID, "status": "cancelled", "scheduledAt": appt.ScheduledAt})
}

func (s *Server) listDocuments(c *gin.Context) {
	items, err := s.store.ListDocumentsForUser(currentUser(c))
	if err != nil {
		serverError(c)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) downloadDocument(c *gin.Context) {
	documentID, err := strconv.ParseInt(c.Param("documentId"), 10, 64)
	if err != nil {
		badRequest(c, "Invalid document reference")
		return
	}
	doc, err := s.store.GetDocument(documentID)
	if err != nil {
		notFound(c, "Document not found")
		return
	}
	c.FileAttachment(doc.StoredPath, doc.Filename)
}

func (s *Server) listConsultations(c *gin.Context) {
	items, err := s.store.ListConsultationsForUser(currentUser(c))
	if err != nil {
		serverError(c)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) listClaims(c *gin.Context) {
	items, err := s.store.ListClaimsForUser(currentUser(c))
	if err != nil {
		serverError(c)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) claimStatus(c *gin.Context) {
	claimID := c.Param("claimId")
	if _, err := strconv.ParseInt(claimID, 10, 64); err != nil {
		badRequest(c, "Invalid claim reference")
		return
	}
	claim, status, err := s.claims.Fetch(claimID)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Claims service unavailable"})
		return
	}
	c.JSON(status, claim)
}

type exportRequest struct {
	PatientID int64 `json:"patientId"`
}

func (s *Server) requestExport(c *gin.Context) {
	var req exportRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.PatientID == 0 {
		badRequest(c, "Choose a patient profile")
		return
	}
	patientID := req.PatientID
	jobID, err := s.store.CreateExportJob(currentUser(c), patientID)
	if err != nil {
		serverError(c)
		return
	}
	s.exports.Enqueue(jobID)
	c.JSON(http.StatusAccepted, gin.H{"id": jobID, "status": "queued"})
}

func (s *Server) listExports(c *gin.Context) {
	items, err := s.store.ListExportJobs(currentUser(c))
	if err != nil {
		serverError(c)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (s *Server) downloadExport(c *gin.Context) {
	jobID, err := strconv.ParseInt(c.Param("jobId"), 10, 64)
	if err != nil {
		badRequest(c, "Invalid export reference")
		return
	}
	job, err := s.store.GetExportJobForUser(jobID, currentUser(c))
	if err != nil {
		notFound(c, "Export not found")
		return
	}
	if job.Status != "ready" {
		c.JSON(http.StatusConflict, gin.H{"error": "Export is still being prepared"})
		return
	}
	c.FileAttachment(job.FilePath, "medical-history-"+strconv.FormatInt(job.ID, 10)+".csv")
}
