package main

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

type Connection struct {
	conn *websocket.Conn
}

type Hub struct {
	messages chan Message
	conns    map[*websocket.Conn]bool
}

func NewHub() *Hub {
	return &Hub{
		messages: make(chan Message, 126),
		conns:    make(map[*websocket.Conn]bool),
	}
}

func (h *Hub) Stop() {
	close(h.messages)
}

func (h *Hub) Connect(conn *websocket.Conn) error {
	h.conns[conn] = true

	// conn.Close()
	// recieve and send messages
	go func() {
		// defer func() {
		// 	h.conns[conn] = false
		// 	conn.Close()
		// }()
		for {
			var msg Message
			err := conn.ReadJSON(&msg)
			if err != nil {
				log.Println("couldn't get message:", err)
				break
			}

			for _conn := range h.conns {
				err = _conn.WriteJSON(msg)
				if err != nil {
					log.Println("error wrtiting message:", err)
					break
				}
			}
		}
	}()

	return nil
}

func (h *Hub) Serve(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("error upgrading:", err)
	}

	h.Connect(conn)
}

type Message struct {
	Text     string `json:"text"`
	Username string `json:"username"`
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("error upgrading:", err)
		return
	}
	defer conn.Close()

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			log.Println("couldn't get message:", err)
			break
		}

		log.Println("message recieved:", string(msg))
		err = conn.WriteMessage(websocket.TextMessage, msg)
		if err != nil {
			log.Println("error wrtiting message:", err)
			break
		}
	}
}

func main() {
	hub := NewHub()
	defer hub.Stop()

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello"))
	})

	mux.HandleFunc("/ws", hub.Serve)

	http.ListenAndServe(":8080", mux)
}
