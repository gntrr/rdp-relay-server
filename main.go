package main

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // TODO: validasi origin di production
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

	log.Println("Relay server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
