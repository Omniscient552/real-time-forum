package handlers

import (
	"net/http"

	"real-time-forum/internal/transport/ws"
	"real-time-forum/internal/utils"
)

// --------------------------------------------------------------------|

// Обработчик приватного чата. http => WebSocket
func (h *Handlers) PrivateChats(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDByContext(r)
	if !ok {
		utils.WriteJSONError(w, http.StatusUnauthorized, "User unauthorized")
		return
	}

	conn, err := h.wsUpg.Upgrade(w, r, nil)
	if err != nil {
		utils.WriteJSONError(w, http.StatusBadRequest, "Bad request")
		return
	}

	client := ws.NewClient(conn, userID, h.chat, h.user)

	h.ws.Register <- client

	go client.WritePump()
	client.ReadPump(h.ws.Broadcast)

	h.ws.Unregister <- client
	client.Conn.Close()
}

// --------------------------------------------------------------------|
