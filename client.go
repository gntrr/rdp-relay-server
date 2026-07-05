package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

type Client struct {
	Name string
	conn *websocket.Conn
	send chan Message
	hub  *Hub
	done chan struct{}
}

func ServeClient(hub *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("[CLIENT] Upgrade error:", err)
		return
	}

	// Tunggu pesan pertama — harus identify dulu siapa clientnya
	_, raw, err := conn.ReadMessage()
	if err != nil {
		conn.Close()
		return
	}

	var msg Message
	if err := json.Unmarshal(raw, &msg); err != nil {
		conn.Close()
		return
	}

	// Validasi token client
	clientTokens := loadClientTokens()
	if !validateClientToken(clientTokens, msg.ClientName, msg.Token) {
		log.Printf("[CLIENT] Token invalid untuk: %s", msg.ClientName)
		conn.WriteJSON(Message{Type: "error", ClientName: "unauthorized"})
		conn.Close()
		return
	}

	client := &Client{
		Name: msg.ClientName,
		conn: conn,
		send: make(chan Message, 10),
		hub:  hub,
		done: make(chan struct{}),
	}

	log.Printf("[CLIENT] IT Support connected: %s", client.Name)

	defer close(client.done) // pastikan pingLoop berhenti pas fungsi ini exit

	// Setup heartbeat, sebelum readPump() dipanggil
	conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})
	conn.SetReadLimit(512 * 1024)

	// Langsung kirim daftar store yang online
	client.Send(Message{
		Type:   MsgStoreList,
		Stores: hub.GetStoreList(),
	})

	go client.writePump()
	go client.pingLoop()

	client.readPump()

	log.Printf("[CLIENT] IT Support disconnected: %s", client.Name)
}

// pingLoop kirim ping frame secara berkala
// kalau pongWait terlampaui (agent tidak balas), ReadMessage di readPump
// akan error karena deadline lewat, dan trigger cleanup
func (c *Client) pingLoop() {
	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()

	for {
		select {
			case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				log.Printf("[CLIENT] Ping gagal untuk %s: %v", c.Name, err)
				return
			}
			case <-c.done:
			return
		}
	}
}

func (c *Client) readPump() {
	defer c.conn.Close()

	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			log.Printf("[CLIENT] %s disconnected: %v", c.Name, err)
			break
		}

		var msg Message
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}

		switch msg.Type {

			case MsgRequestRemote:
				agent, ok := c.hub.GetAgent(msg.StoreID)
				if !ok {
					c.Send(Message{Type: "error", SessionID: "store_offline"})
					continue
				}

				sessionID := generateSessionID() // pakai helper yang udah ada, atau uuid
				session := c.hub.CreateSession(sessionID, agent, c)

				agent.Send(Message{
					Type:      MsgRemoteRequest,
					SessionID: session.ID,
					Requester: c.Name,
				})

			case MsgTunnelData:
				session, ok := c.hub.GetSession(msg.SessionID)
				if !ok {
					continue
				}
				session.ForwardToAgent(msg.Data)

			case MsgTunnelClose:
				session, ok := c.hub.GetSession(msg.SessionID)
				if !ok {
					continue
				}
				session.CloseFromClient()
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	defer c.conn.Close()

	for {
		select {
		case msg, ok := <-c.send:
			if !ok {
				return
			}
			c.conn.WriteJSON(msg)

		case <-ticker.C:
			c.conn.WriteMessage(websocket.PingMessage, nil)
		}
	}
}

func (c *Client) Send(msg Message) {
	c.send <- msg
}
