package main

import (
	"fmt"
	"io"
	"log"
	"net"

	"github.com/google/uuid"
)

type Session struct {
	ID         string
	Agent      *Agent
	Client     *Client
	hub        *Hub
	responseCh chan bool
}

func NewSession(agent *Agent, client *Client, hub *Hub) *Session {
	return &Session{
		ID:         uuid.NewString(),
		Agent:      agent,
		Client:     client,
		hub:        hub,
		responseCh: make(chan bool, 1),
	}
}

// Dipanggil saat agent jawab accept/reject
func (s *Session) HandleAgentResponse(accepted bool) {
	s.responseCh <- accepted
}

// Dipanggil setelah session dibuat, tunggu response agent
func (s *Session) WaitAndBridge() {
	s.hub.AddSession(s)
	defer s.hub.RemoveSession(s.ID)

	// Notify agent ada request masuk
	s.Agent.Send(Message{
		Type:      MsgRemoteRequest,
		SessionID: s.ID,
		Requester: s.Client.Name,
	})

	// Tunggu response dari operator kasir (timeout bisa ditambahkan)
	accepted := <-s.responseCh

	if !accepted {
		s.Client.Send(Message{
			Type:      MsgRemoteResult,
			SessionID: s.ID,
			Accepted:  false,
		})
		return
	}

	// Dapat port kosong
	port, listener, err := getFreePort()
	if err != nil {
		log.Println("[SESSION] Gagal dapat port:", err)
		return
	}

	// Kasih tau client port RDP-nya
	s.Client.Send(Message{
		Type:      MsgRemoteResult,
		SessionID: s.ID,
		Accepted:  true,
		RDPPort:   port,
	})

	log.Printf("[SESSION] Bridge aktif: session=%s port=%d", s.ID, port)

	// Terima koneksi RDP dari client di port dinamis
	go s.bridgeRDP(listener)
}

func (s *Session) bridgeRDP(listener net.Listener) {
	defer listener.Close()

	// Terima satu koneksi RDP dari IT support
	clientConn, err := listener.Accept()
	if err != nil {
		return
	}
	defer clientConn.Close()

	// Koneksi ke RDP lokal di PC kasir via agent
	// Note: ini simplified — di implementasi penuh,
	// agent perlu forward TCP juga via WebSocket
	agentConn, err := net.Dial("tcp", fmt.Sprintf("%s:3389", s.Agent.StoreID))
	if err != nil {
		log.Println("[SESSION] Gagal konek ke agent RDP:", err)
		return
	}
	defer agentConn.Close()

	// Pipe dua arah
	go io.Copy(agentConn, clientConn)
	io.Copy(clientConn, agentConn)

	log.Printf("[SESSION] Sesi selesai: %s", s.ID)
}

func getFreePort() (int, net.Listener, error) {
	// Cari port kosong di range 9000-9100
	for port := 9000; port <= 9100; port++ {
		l, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", port))
		if err == nil {
			return port, l, nil
		}
	}
	return 0, nil, fmt.Errorf("no free port available")
}
