package main

type MessageType string

const (
	// Agent → Relay
	MsgRegister       MessageType = "register"
	MsgRemoteResponse MessageType = "remote_response"
	MsgPong           MessageType = "pong"

	// Client → Relay
	MsgRequestRemote MessageType = "request_remote"
	MsgPing          MessageType = "ping"

	// Relay → Agent
	MsgRemoteRequest MessageType = "remote_request"

	// Relay → Client
	MsgRemoteResult MessageType = "remote_result"
	MsgStoreList    MessageType = "store_list"

	// Relay → Agent & Client
	MsgTunnelData  MessageType = "tunnel_data"  // payload: base64 TCP bytes
	MsgTunnelClose MessageType = "tunnel_close" // sesi tunnel ditutup
)

type Message struct {
	Type MessageType `json:"type"`

	// Register (agent)
	StoreID string `json:"store_id,omitempty"`
	Token   string `json:"token,omitempty"`

	// Request remote (client)
	ClientName string `json:"client_name,omitempty"`

	// Session
	SessionID string `json:"session_id,omitempty"`
	Requester string `json:"requester,omitempty"`
	Accepted  bool   `json:"accepted,omitempty"`
	RDPPort   int    `json:"rdp_port,omitempty"`

	// Store list
	Stores []StoreInfo `json:"stores,omitempty"`

	// Tunnel data
	Data []byte `json:"data,omitempty"` // raw TCP bytes
}

type StoreInfo struct {
	StoreID string `json:"store_id"`
	Online  bool   `json:"online"`
}
