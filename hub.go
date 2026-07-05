package main

import (
	"log"
	"sync"
)

type Hub struct {
	mu sync.RWMutex

	// store_id → agent connection
	agents map[string]*Agent

	// session_id → session aktif
	sessions map[string]*Session
}

func NewHub() *Hub {
	return &Hub{
		agents:   make(map[string]*Agent),
		sessions: make(map[string]*Session),
	}
}

func (h *Hub) RegisterAgent(agent *Agent) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.agents[agent.StoreID] = agent
	log.Printf("[HUB] Agent registered: %s", agent.StoreID)
}

func (h *Hub) UnregisterAgent(storeID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	delete(h.agents, storeID)
	log.Printf("[HUB] Agent unregistered: %s", storeID)
}

func (h *Hub) GetAgent(storeID string) (*Agent, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	agent, ok := h.agents[storeID]
	return agent, ok
}

func (h *Hub) AddSession(session *Session) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.sessions[session.ID] = session
	log.Printf("[HUB] Session added: %s", session.ID)
}

func (h *Hub) RemoveSession(sessionID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	delete(h.sessions, sessionID)
	log.Printf("[HUB] Session removed: %s", sessionID)
}

func (h *Hub) GetSession(sessionID string) (*Session, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	session, ok := h.sessions[sessionID]
	return session, ok
}

func (h *Hub) GetStoreList() []StoreInfo {
	h.mu.RLock()
	defer h.mu.RUnlock()

	stores := []StoreInfo{}
	for id := range h.agents {
		stores = append(stores, StoreInfo{StoreID: id, Online: true})
	}
	return stores
}

func (h *Hub) CreateSession(id string, agent *Agent, client *Client) *Session {
	session := NewSession(id, agent, client, h)
	h.AddSession(session)
	return session
}
