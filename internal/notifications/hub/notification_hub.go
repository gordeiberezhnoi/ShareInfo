package hub

import (
	"encoding/json"
	"log"
	"sync"
)

type Client struct {
	UserID int
	Send   chan []byte
}

type NotificationHub struct {
	clients    map[int]*Client 
	broadcast  chan *Message
	register   chan *Client
	unregister chan *Client
	mu         sync.RWMutex
}

type Message struct {
	UserID int
	Data   interface{}
}


func NewNotificationHub() *NotificationHub {
	return &NotificationHub{
		clients:    make(map[int]*Client),
		broadcast:  make(chan *Message, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (h *NotificationHub) Run() {
	log.Println("[NotificationHub] Запущен")
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client.UserID] = client
			h.mu.Unlock()
			log.Printf("[NotificationHub] Клиент зарегистрирован: userID=%d, total=%d", client.UserID, len(h.clients))

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client.UserID]; ok {
				delete(h.clients, client.UserID)
				close(client.Send)
				log.Printf("[NotificationHub] Клиент отключен: userID=%d, total=%d", client.UserID, len(h.clients))
			}
			h.mu.Unlock()

		case message := <-h.broadcast:
			h.mu.RLock()
			client, ok := h.clients[message.UserID]
			h.mu.RUnlock()

			if ok {
				data, err := json.Marshal(message.Data)
				if err != nil {
					log.Printf("[NotificationHub] Ошибка маршаллинга сообщения: %v", err)
					continue
				}

				select {
				case client.Send <- data:
					log.Printf("[NotificationHub] Собщение отправлено к userID=%d", message.UserID)
				default:
					h.mu.Lock()
					delete(h.clients, client.UserID)
					close(client.Send)
					h.mu.Unlock()
					log.Printf("[NotificationHub] Клиент отключен, канал переполнен: userID=%d", client.UserID)
				}
			}
		}
	}
}

func (h *NotificationHub) Register(client *Client) {
	h.register <- client
}

func (h *NotificationHub) Unregister(client *Client) {
	h.unregister <- client
}


func (h *NotificationHub) Broadcast(userID int, data interface{}) {
	h.broadcast <- &Message{
		UserID: userID,
		Data:   data,
	}
}
