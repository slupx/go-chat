package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

// Auth
var auth = make(map[string]*Client)

func GenerateToken(length int) string {
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		log.Println("error generating token:", err)
		return ""
	}
	return hex.EncodeToString(b)
}

func Login(client *Client) {
	token := GenerateToken(7)
	auth[token] = client
}

func Logout(token string) {
	if _, ok := auth[token]; !ok {
		log.Println("no token")
	}
	delete(auth, token)
}

// Client
type Client struct {
	hub  *Hub
	conn *websocket.Conn
}

// Hub
type Hub struct {
	messages chan []byte
	clients  map[*Client]bool
}

func NewHub() *Hub {
	return &Hub{
		messages: make(chan []byte, 126),
		clients:  make(map[*Client]bool),
	}
}

func (h *Hub) Stop() {
	close(h.messages)
}

func (h *Hub) Connect(client *Client) error {
	h.clients[client] = true

	go func() {
		defer client.conn.Close()
		for {
			_, msg, err := client.conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					log.Printf("error: %v", err)
					break
				}
			}
			for _client := range h.clients {
				_client.conn.WriteMessage(websocket.TextMessage, msg)
			}
		}
	}()

	return nil
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func (h *Hub) Serve(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("error upgrading:", err)
	}

	client := &Client{hub: h, conn: conn}
	h.Connect(client)
}

func main() {
	hub := NewHub()
	defer hub.Stop()

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Println("aaa")
		w.Write([]byte("Hello"))
	})

	mux.HandleFunc("/ws", hub.Serve)

	fmt.Println("Serve...")
	http.ListenAndServe(":8080", mux)
}
