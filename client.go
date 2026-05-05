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
		return
	}

	var msg Message
	if err := json.Unmarshal(raw, &msg); err != nil {
		conn.Close()
		return
	}

	client := &Client{
		Name: msg.ClientName,
		conn: conn,
		send: make(chan Message, 10),
		hub:  hub,
	}

	log.Printf("[CLIENT] IT Support connected: %s", client.Name)

	// Langsung kirim daftar store yang online
	client.Send(Message{
		Type:   MsgStoreList,
		Stores: hub.GetStoreList(),
	})

	go client.writePump()
	client.readPump()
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
				// Store tidak online
				c.Send(Message{
					Type:      MsgRemoteResult,
					SessionID: "",
					Accepted:  false,
				})
				continue
			}

			// Buat session & tunggu response agent
			session := NewSession(agent, c, c.hub)
			go session.WaitAndBridge()

		case MsgPong:
			// heartbeat balik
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
