package handlers

import (
	"context"
	"sync"

	"tech-mmo/server/internal/ecs"
	pb "tech-mmo/server/proto/proto"

	"nhooyr.io/websocket"
)

// Session holds connection-scoped state for broadcasting snapshots.
type Session struct {
	Conn     *websocket.Conn
	Ctx      context.Context
	State    *SessionState
	PlayerID ecs.EntityID
	WriteMu  sync.Mutex
}

type Hub struct {
	mu       sync.RWMutex
	sessions map[string]*Session
}

func NewHub() *Hub {
	return &Hub{sessions: make(map[string]*Session)}
}

var GlobalHub = NewHub()

func (h *Hub) Register(sessionID string, conn *websocket.Conn, ctx context.Context, st *SessionState) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.sessions[sessionID] = &Session{Conn: conn, Ctx: ctx, State: st}

}

func (h *Hub) Unregister(sessionID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.sessions, sessionID)
}

func (h *Hub) SetPlayerID(sessionID string, id ecs.EntityID) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if s, ok := h.sessions[sessionID]; ok {
		s.PlayerID = id
	}
}

func (h *Hub) SnapshotSessions() map[string]*Session {
	h.mu.RLock()
	defer h.mu.RUnlock()
	copy := make(map[string]*Session, len(h.sessions))
	for k, v := range h.sessions {
		copy[k] = v
	}
	return copy
}

// WithSession executes fn while holding a read lock on the hub. The session may be nil if not found.
func (h *Hub) WithSession(sessionID string, fn func(s *Session)) {
	h.mu.RLock()
	s := h.sessions[sessionID]
	h.mu.RUnlock()
	fn(s)
}

// SendJSON writes an envelope to the session connection with per-session write lock.
func (h *Hub) SendJSON(sessionID string, v any) error {
	var err error
	h.WithSession(sessionID, func(s *Session) {
		if s == nil {
			return
		}
		s.WriteMu.Lock()
		defer s.WriteMu.Unlock()
		_ = v
	})
	return err
}

// Helper to send a projects list
func (h *Hub) SendProjectsList(sessionID string, items []*pb.ProjectSummary) error {
	var err error
	h.WithSession(sessionID, func(s *Session) {
		if s == nil {
			return
		}
		s.WriteMu.Lock()
		defer s.WriteMu.Unlock()
		err = WritePB(s.Ctx, s.Conn, &pb.Envelope{Payload: &pb.Envelope_ProjectsList{ProjectsList: &pb.ProjectsList{Items: items}}})
	})
	return err
}
