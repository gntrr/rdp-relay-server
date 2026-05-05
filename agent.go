package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

type Agent struct {
	StoreID string
	conn    *websocket.Conn
	send    chan Message
	hub     *Hub
}

func ServeAgent(hub *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("[AGENT] Upgrade error:", err)
		return
	}

	// Tunggu pesan register dulu
	_, raw, err := conn.ReadMessage()
	if err != nil {
		return
	}

	var msg Message
	if err := json.Unmarshal(raw, &msg); err != nil || msg.Type != MsgRegister {
		conn.Close()
		return
	}

	// TODO: validasi token msg.Token di sini
	tokens := loadTokens()
	if !validateToken(tokens, msg.StoreID, msg.Token) {
		log.Printf("[AGENT] Token invalid untuk store: %s", msg.StoreID)
		conn.WriteJSON(Message{Type: "error", StoreID: "unauthorized"})
		conn.Close()
		return
	}

	agent := &Agent{
		StoreID: msg.StoreID,
		conn:    conn,
		send:    make(chan Message, 10),
		hub:     hub,
	}

	hub.RegisterAgent(agent)
	defer hub.UnregisterAgent(agent.StoreID)

	// Goroutine untuk kirim pesan ke agent
	go agent.writePump()

	// Baca pesan dari agent (blocking)
	agent.readPump()
}

func (a *Agent) readPump() {
	defer a.conn.Close()

	a.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	a.conn.SetPongHandler(func(string) error {
		a.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, raw, err := a.conn.ReadMessage()
		if err != nil {
			log.Printf("[AGENT] %s disconnected: %v", a.StoreID, err)
			break
		}

		var msg Message
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}

		switch msg.Type {

		case MsgRemoteResponse:
			// Agent jawab accept/reject dari operator kasir
			session, ok := a.hub.GetSession(msg.SessionID)
			if !ok {
				continue
			}
			session.HandleAgentResponse(msg.Accepted)

		case MsgTunnelData:
			// Data RDP dari relay (berasal dari IT support)
			// Forward ke RDP lokal di PC kasir
			session, ok := a.hub.GetSession(msg.SessionID)
			if !ok {
				continue
			}
			go session.ForwardToLocal(msg.Data)

		case MsgTunnelClose:
			session, ok := a.hub.GetSession(msg.SessionID)
			if !ok {
				continue
			}
			session.CloseFromAgent()

		case MsgPong:
			// heartbeat balik
		}
	}
}

func (a *Agent) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	defer a.conn.Close()

	for {
		select {
		case msg, ok := <-a.send:
			if !ok {
				return
			}
			a.conn.WriteJSON(msg)

		case <-ticker.C:
			// Kirim ping tiap 30 detik
			a.conn.WriteMessage(websocket.PingMessage, nil)
		}
	}
}

func (a *Agent) Send(msg Message) {
	a.send <- msg
}
