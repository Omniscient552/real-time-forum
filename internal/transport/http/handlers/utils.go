package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"real-time-forum/internal/config"
	"real-time-forum/internal/models"
	"real-time-forum/internal/services"
	"real-time-forum/internal/transport/ws"

	"github.com/gorilla/websocket"
)

// --------------------------------------------------------------------|

const postID = "post_id"

// --------------------------------------------------------------------|

type Handlers struct {
	cfg      *config.Config
	auth     *services.AuthService
	post     *services.PostService
	comment  *services.CommentService
	like     *services.LikeService
	chat     *services.ChatService
	user     *services.UserService
	category *services.CategoryService
	ws       *ws.Hub
	wsUpg    *websocket.Upgrader
}

// --------------------------------------------------------------------|

// Создает новый Handlers
func NewHandlers(cfg *config.Config, db *sql.DB) *Handlers {
	hub := ws.NewHub()
	go hub.Run()

	return &Handlers{
		cfg:      cfg,
		auth:     services.NewAuthService(db),
		post:     services.NewPostService(db),
		comment:  services.NewCommentService(db),
		like:     services.NewLikeService(db),
		chat:     services.NewChatService(db),
		user:     services.NewUserService(db),
		category: services.NewCategoryService(db),
		ws:       hub,
		wsUpg: &websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				origin := r.Header.Get("Origin")
				// Проверяем разрешенные origins
				for _, allowed := range cfg.AllowedOrigins {
					if origin == allowed {
						return true
					}
				}
				// Для локальной разработки
				return origin == "http://localhost:8080" || origin == ""
			},
		},
	}
}

// --------------------------------------------------------------------|

// Возвращает ID пользователя из контекста
func getUserIDByContext(r *http.Request) (int, bool) {
	userID, ok := r.Context().Value(models.UserIDKey).(int)
	return userID, ok
}

// --------------------------------------------------------------------|

// Возвращает ID из пути
func getIDByRequest(r *http.Request, target string) (int, error) {
	idStr := r.PathValue(target)
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return 0, err
	}
	return id, nil
}

// --------------------------------------------------------------------|
