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
	done 	chan struct{} // stop signal for writePump/pingLoop
}

const (
	pongWait = 60 * time.Second // max waiting pong before died
	pingPeriod = (pongWait * 9) // send ping faster than pongWait
	writeWait = 10 * time.Second // max time for write message
)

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
		done: 	make(chan struct{}),
	}

	hub.RegisterAgent(agent)
	defer hub.UnregisterAgent(agent.StoreID)
	defer close(agent.done)

	// Setup heartbeat
	conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})
	conn.SetReadLimit(512 * 1024)

	// Goroutine untuk kirim pesan ke agent
	go agent.writePump()

	// Goroutine untuk kirim ping berkala
	go agent.pingLoop()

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
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("[AGENT] Unexpected close untuk %s: %v", a.StoreID, err)
			} else {
				log.Printf("[AGENT] %s disconnected: %v", a.StoreID, err)
			}
			return
		}

		var msg Message
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}

		switch msg.Type {

			case MsgRemoteResponse:
				session, ok := a.hub.GetSession(msg.SessionID)
				if !ok {
					continue
				}
				if msg.Accepted {
					session.Client.Send(Message{
						Type:      MsgRemoteResult,
						SessionID: session.ID,
						Accepted:  true,
					})
				} else {
					session.Client.Send(Message{
						Type:      MsgRemoteResult,
						SessionID: session.ID,
						Accepted:  false,
					})
					a.hub.RemoveSession(session.ID)
				}

			case MsgTunnelData:
				session, ok := a.hub.GetSession(msg.SessionID)
				if !ok {
					continue
				}
				session.ForwardToClient(msg.Data)

			case MsgTunnelClose:
				session, ok := a.hub.GetSession(msg.SessionID)
				if !ok {
					continue
				}
				session.CloseFromAgent()
		}
	}
}

func (a *Agent) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	defer a.conn.Close()

	for msg := range a.send {
		a.conn.SetWriteDeadline(time.Now().Add(writeWait))
		if err := a.conn.WriteJSON(msg); err != nil {
			log.Printf("[AGENT] Write error untuk %s: %v", a.StoreID, err)
			return
		}
	}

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

// pingLoop kirim ping frame secara berkala
// kalau pongWait terlampaui (agent tidak balas), ReadMessage di readPump
// akan error karena deadline lewat, dan trigger cleanup
func (a *Agent) pingLoop() {
	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()

	for {
		select {
			case <-ticker.C:
			a.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := a.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				log.Printf("[AGENT] Ping gagal untuk %s: %v", a.StoreID, err)
				return
			}
			case <-a.done:
			return
		}
	}
}
