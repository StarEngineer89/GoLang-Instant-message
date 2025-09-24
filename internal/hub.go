package internal

import (
	"sync"
)

// client represents a websocket connection
type Hub struct {
	Clients    map[*Client]bool
	Rooms      map[string]map[*Client]bool // channel -> Clients
	Register   chan *Client
	Unregister chan *Client
	Broadcast  chan *Message
	Mu         sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		Clients:    make(map[*Client]bool),
		Rooms:      make(map[string]map[*Client]bool),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Broadcast:  make(chan *Message, 256),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.Mu.Lock()
			h.Clients[client] = true
			if client.channel != "" {
				if _, ok := h.Rooms[client.channel]; !ok {
					h.Rooms[client.channel] = make(map[*Client]bool)
				}
				h.Rooms[client.channel][client] = true
			}
			h.Mu.Unlock()

		case client := <-h.Unregister:
			h.Mu.Lock()
			if _, ok := h.Clients[client]; ok {
				delete(h.Clients, client)
				close(client.send)
			}
			if client.channel != "" {
				if room, ok := h.Rooms[client.channel]; ok {
					if _, exists := room[client]; exists {
						delete(room, client)
						if len(room) == 0 {
							delete(h.Rooms, client.channel)
						}
					}
				}
			}
			h.Mu.Unlock()

		case message := <-h.Broadcast:
			h.Mu.RLock()
			if room, ok := h.Rooms[message.ChannelID]; ok {
				for client := range room {
					select {
					case client.send <- message:
					default:
						close(client.send)
						delete(room, client)
					}
				}
			}
			h.Mu.RUnlock()
		}
	}
}
