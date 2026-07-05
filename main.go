package main

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var allowedOrigins = loadAllowedOrigins()
var upgrader = websocket.Upgrader{
	ReadBufferSize: 1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")

		// Kalau ALLOWED_ORIGINS nggak di-set sama sekali → mode dev, allow semua
		// (biar nggak ribet pas development lokal)
		if len(allowedOrigins) == 0 {
			return true
		}

		// Origin kosong (misal dari Tauri native app yang nggak kirim header ini)
		if origin == "" {
			return true
		}

		return allowedOrigins[origin]
	},
}

func main() {
	hub := NewHub()

	// Endpoint untuk agent (PC kasir)
	http.HandleFunc("/agent", func(w http.ResponseWriter, r *http.Request) {
		ServeAgent(hub, w, r)
	})

	// Endpoint untuk client (IT support)
	http.HandleFunc("/client", func(w http.ResponseWriter, r *http.Request) {
		ServeClient(hub, w, r)
	})

	// Endpoint health check
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
	    w.WriteHeader(http.StatusOK)
	})

	log.Println("Relay server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
