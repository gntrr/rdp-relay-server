package main

import (
	"sync"

	"github.com/google/uuid"
)

type Session struct {
	ID     string
	Agent  *Agent
	Client *Client
	hub    *Hub

	mu     sync.RWMutex
	closed bool
}

func NewSession(id string, agent *Agent, client *Client, hub *Hub) *Session {
	return &Session{
		ID:     id,
		Agent:  agent,
		Client: client,
		hub:    hub,
	}
}

func generateSessionID() string {
	return uuid.NewString()
}

// ForwardToClient — data RDP dari agent (PC kasir) diteruskan ke client (IT support)
func (s *Session) ForwardToClient(data []byte) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.Client == nil {
		return
	}
	s.Client.Send(Message{
		Type:      MsgTunnelData,
		SessionID: s.ID,
		Data:      data,
	})
}

// ForwardToAgent — data RDP dari client (IT support) diteruskan ke agent (PC kasir)
func (s *Session) ForwardToAgent(data []byte) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.Agent == nil {
		return
	}
	s.Agent.Send(Message{
		Type:      MsgTunnelData,
		SessionID: s.ID,
		Data:      data,
	})
}

// Close menutup session dari kedua sisi dan cleanup dari hub
func (s *Session) Close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	agent, client := s.Agent, s.Client
	s.mu.Unlock()

	if agent != nil {
		agent.Send(Message{Type: MsgTunnelClose, SessionID: s.ID})
	}
	if client != nil {
		client.Send(Message{Type: MsgTunnelClose, SessionID: s.ID})
	}
	s.hub.RemoveSession(s.ID)
}

func (s *Session) CloseFromAgent()  { s.Close() }
func (s *Session) CloseFromClient() { s.Close() }
