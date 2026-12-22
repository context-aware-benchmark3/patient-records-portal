package web

import (
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{}

type chatClient struct {
	conn   *websocket.Conn
	mu     sync.Mutex
	userID int64
	name   string
	room   int64
}

func (cl *chatClient) send(v any) {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	_ = cl.conn.WriteJSON(v)
}

type chatHub struct {
	mu    sync.Mutex
	rooms map[int64]map[*chatClient]bool
}

func newChatHub() *chatHub {
	return &chatHub{rooms: map[int64]map[*chatClient]bool{}}
}

func (h *chatHub) join(cl *chatClient, room int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if members, ok := h.rooms[cl.room]; ok {
		delete(members, cl)
	}
	if h.rooms[room] == nil {
		h.rooms[room] = map[*chatClient]bool{}
	}
	h.rooms[room][cl] = true
	cl.room = room
}

func (h *chatHub) leave(cl *chatClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if members, ok := h.rooms[cl.room]; ok {
		delete(members, cl)
	}
}

func (h *chatHub) currentRoom(cl *chatClient) int64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return cl.room
}

func (h *chatHub) broadcast(room int64, v any) {
	h.mu.Lock()
	members := make([]*chatClient, 0, len(h.rooms[room]))
	for cl := range h.rooms[room] {
		members = append(members, cl)
	}
	h.mu.Unlock()
	for _, cl := range members {
		cl.send(v)
	}
}

type chatMessage struct {
	Action         string `json:"action"`
	ConsultationID int64  `json:"consultationId"`
	Body           string `json:"body"`
}

func (s *Server) consultationSocket(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	client := &chatClient{conn: conn, userID: currentUser(c), name: c.GetString("name")}
	defer func() {
		s.hub.leave(client)
		conn.Close()
	}()
	for {
		var msg chatMessage
		if err := conn.ReadJSON(&msg); err != nil {
			return
		}
		switch msg.Action {
		case "join":
			s.joinConsultation(client, msg)
		case "send":
			s.postConsultationMessage(client, msg)
		}
	}
}

func (s *Server) joinConsultation(client *chatClient, msg chatMessage) {
	consultationID := msg.ConsultationID
	history, err := s.store.MessagesForConsultation(consultationID)
	if err != nil {
		client.send(gin.H{"type": "error", "message": "Consultation unavailable"})
		return
	}
	s.hub.join(client, consultationID)
	client.send(gin.H{"type": "history", "consultationId": consultationID, "messages": history})
}

func (s *Server) postConsultationMessage(client *chatClient, msg chatMessage) {
	room := s.hub.currentRoom(client)
	body := strings.TrimSpace(msg.Body)
	if room == 0 || body == "" {
		return
	}
	saved, err := s.store.AddMessage(room, client.userID, client.name, body)
	if err != nil {
		client.send(gin.H{"type": "error", "message": "Message not sent"})
		return
	}
	s.hub.broadcast(room, gin.H{"type": "message", "message": saved})
}
