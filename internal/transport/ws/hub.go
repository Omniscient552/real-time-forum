package ws

import (
	"log"
	"time"

	"real-time-forum/internal/models"
)

// --------------------------------------------------------------------|

type Hub struct {
	Clients    map[int]*Client
	Register   chan *Client
	Unregister chan *Client
	Broadcast  chan models.Message
}

// --------------------------------------------------------------------|

// Создаёт новый Hub
func NewHub() *Hub {
	return &Hub{
		Clients:    make(map[int]*Client),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Broadcast:  make(chan models.Message),
	}
}

// --------------------------------------------------------------------|

// Гоурутина, которая управляет каналами
func (hub *Hub) Run() {
	time.Sleep(time.Second)
	for {
		select {
		case client := <-hub.Register:
			hub.Clients[client.userID] = client
			log.Printf("User %d connected to WS", client.userID)

			// Устанавливаем онлайн статус
			if err := client.us.SetUserOnline(client.userID, true); err != nil {
				log.Printf("Failed to set user %d online: %v", client.userID, err)
			}

			// Отправляем обновленный список всем клиентам
			hub.broadcastUserList()

		case client := <-hub.Unregister:
			if _, ok := hub.Clients[client.userID]; ok {
				// Устанавливаем оффлайн статус
				if err := client.us.SetUserOnline(client.userID, false); err != nil {
					log.Printf("Failed to set user %d offline: %v", client.userID, err)
				}

				delete(hub.Clients, client.userID)
				close(client.send)
				log.Printf("User %d disconnected from WS", client.userID)
			}

			// Отправляем обновленный список всем клиентам
			hub.broadcastUserList()

		case msg := <-hub.Broadcast:
			if msg.Type == "typing" {
				if recipient, ok := hub.Clients[msg.RecipientID]; ok {
					hub.sendToClient(recipient, msg)
				}
				continue
			}

			// Отправляем сообщение И отправителю, И получателю
			if recipient, ok := hub.Clients[msg.RecipientID]; ok {
				hub.sendToClient(recipient, msg)
			}
			if sender, ok := hub.Clients[msg.SenderID]; ok {
				hub.sendToClient(sender, msg)
			}
			hub.broadcastUserList()
		}
	}
}

// --------------------------------------------------------------------|

// Отправляет обновленный список пользователей всем подключенным клиентам
func (hub *Hub) broadcastUserList() {
	for id, cl := range hub.Clients {
		users, err := cl.us.GetAllUsers(id)
		if err != nil {
			log.Printf("Failed to get users for client %d: %v", id, err)
			continue
		}

		hub.sendToClient(cl, users)
	}
}

// --------------------------------------------------------------------|

// Отправляет сообщение клиентам
func (hub *Hub) sendToClient(client *Client, msg any) {
	select {
	case client.send <- msg:
		// Успешно отправлено
	default:
		// Канал переполнен - клиент не успевает обрабатывать
		log.Printf("Client %d channel full, disconnecting", client.userID)
		delete(hub.Clients, client.userID)
	}
}

// --------------------------------------------------------------------|
