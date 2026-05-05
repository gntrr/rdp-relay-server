package main

import (
	"fmt"
	"log"
	"net"
	"sync"

	"github.com/google/uuid"
)

type Session struct {
	ID         string
	Agent      *Agent
	Client     *Client
	Port       int
	hub        *Hub
	responseCh chan bool
	fromAgent  chan []byte
	mu         sync.RWMutex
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

// Bridge via WebSocket
func (s *Session) bridgeRDP(listener net.Listener) {
	defer listener.Close()
	defer s.hub.RemoveSession(s.ID)

	log.Printf("[SESSION] Menunggu koneksi RDP dari IT support, port=%d", s.Port)

	// Terima koneksi RDP dari IT support
	itConn, err := listener.Accept()
	if err != nil {
		log.Println("[SESSION] Listener error:", err)
		return
	}
	defer itConn.Close()

	log.Printf("[SESSION] IT Support konek via RDP, mulai bridge...")

	// Channel untuk data dari agent → IT support
	fromAgent := make(chan []byte, 100)

	// Simpan channel ini di session agar agent bisa kirim data kesini
	s.mu.Lock()
	s.fromAgent = fromAgent
	s.mu.Unlock()

	// Beritahu agent untuk mulai connect ke RDP lokal
	s.Agent.Send(Message{
		Type:      MsgRemoteRequest,
		SessionID: s.ID,
	})

	// Goroutine: baca dari IT support, kirim ke agent via WebSocket
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := itConn.Read(buf)
			if err != nil {
				s.Agent.Send(Message{
					Type:      MsgTunnelClose,
					SessionID: s.ID,
				})
				return
			}

			// Kirim ke agent sebagai WebSocket message
			data := make([]byte, n)
			copy(data, buf[:n])
			s.Agent.Send(Message{
				Type:      MsgTunnelData,
				SessionID: s.ID,
				Data:      data,
			})
		}
	}()

	// Baca data dari agent, forward ke IT support
	for data := range fromAgent {
		if _, err := itConn.Write(data); err != nil {
			break
		}
	}

	log.Printf("[SESSION] Bridge selesai: %s", s.ID)
}

// Dipanggil saat agent kirim data RDP balik ke relay
func (s *Session) PushFromAgent(data []byte) {
	s.mu.RLock()
	ch := s.fromAgent
	s.mu.RUnlock()

	if ch != nil {
		ch <- data
	}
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

// ForwardToLocal — dipanggil relay saat ada data dari IT support
// Agent akan forward data ini ke RDP lokal (localhost:3389)
func (s *Session) ForwardToLocal(data []byte) {
	s.mu.RLock()
	ch := s.fromAgent
	s.mu.RUnlock()

	if ch != nil {
		ch <- data
	}
}

// CloseFromAgent — dipanggil relay saat IT support disconnect
func (s *Session) CloseFromAgent() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.fromAgent != nil {
		close(s.fromAgent)
		s.fromAgent = nil
	}
}
