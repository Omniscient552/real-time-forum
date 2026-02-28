package ws

import (
	"encoding/json"
	"log"
	"time"

	"real-time-forum/internal/models"
	"real-time-forum/internal/services"

	"github.com/gorilla/websocket"
)

// --------------------------------------------------------------------|

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 2048
)

// --------------------------------------------------------------------|

type Client struct {
	Conn   *websocket.Conn
	userID int
	send   chan any
	chat   *services.ChatService
	us     *services.UserService
}

// --------------------------------------------------------------------|

// Создаёт нового клиента
func NewClient(conn *websocket.Conn, userID int, chat *services.ChatService, us *services.UserService) *Client {
	return &Client{
		Conn:   conn,
		userID: userID,
		send:   make(chan any, 4),
		chat:   chat,
		us:     us,
	}
}

// --------------------------------------------------------------------|

// Чтение из WS → обработка → сохранение → отправка получателю
func (c *Client) ReadPump(broadcast chan<- models.Message) {
	c.Conn.SetReadLimit(maxMessageSize)
	c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, data, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WS error: %v", err)
			}
			break
		}

		var msg models.Message
		if err := json.Unmarshal(data, &msg); err != nil {
			log.Println("WS JSON error:", err)
			continue
		}

		// Принудительно устанавливаем отправителя
		msg.SenderID = c.userID

		if msg.Type == "typing" {
			broadcast <- msg
			continue
		}

		// Сохраняем в БД
		fullMsg, err := c.chat.AddMessage(msg)
		if err != nil {
			log.Println("Error read pump:", err)
			continue
		}

		// Отправить в HUB
		broadcast <- *fullMsg
	}
}

// --------------------------------------------------------------------|

// Запись данных клиенту
func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)

	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))

			if !ok {
				// хаб закрыл канал
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			data, err := json.Marshal(msg)
			if err != nil {
				log.Printf("JSON marshal error: %v", err)
				return
			}

			if err := c.Conn.WriteMessage(websocket.TextMessage, data); err != nil {
				log.Printf("WS write error for user %d: %v", c.userID, err)
				return
			}

		case <-ticker.C:
			// ping
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// --------------------------------------------------------------------|
