package http

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"real-time-forum/internal/config"
	"real-time-forum/internal/transport/http/handlers"
)

// --------------------------------------------------------------------|

// Регистрация Маршрутов
func RegisterRoutes(cfg *config.Config, db *sql.DB) *http.ServeMux {
	mux := http.NewServeMux()

	h := handlers.NewHandlers(cfg, db)

	// Доступные для не авторизованных пользователей
	mux.HandleFunc("POST /api/register", h.Register)
	mux.HandleFunc("POST /api/login", h.Login)

	// Досупные только для авторизованным пользователем
	protected := http.NewServeMux()

	// AUTH
	protected.HandleFunc("POST /api/logout", h.Logout)
	protected.HandleFunc("GET /api/me", h.Me)

	// USERS
	protected.HandleFunc("GET /api/users", h.GetAllUsers)

	// POSTS
	protected.HandleFunc("POST /api/posts", h.CreatePost)
	protected.HandleFunc("GET /api/posts", h.GetAllPosts)
	protected.HandleFunc("GET /api/posts/{post_id}", h.GetPost)
	protected.HandleFunc("GET /api/me/posts", h.MePosts)
	protected.HandleFunc("GET /api/me/liked", h.MePostsLiked)

	// CATERGORY
	protected.HandleFunc("GET /api/categories", h.GetCategories)

	// COMMENTS
	protected.HandleFunc("POST /api/posts/{post_id}/comments", h.CreateComment)

	// LIKES
	protected.HandleFunc("POST /api/posts/{post_id}/reaction", h.SetReaction)
	protected.HandleFunc("POST /api/comments/{comment_id}/reaction", h.SetReaction)

	// MESSAGES
	protected.HandleFunc("GET /api/messages/{user_id}", h.GetMessageHistory)

	// WEBSOCKET (CHAT)
	mux.HandleFunc("GET /ws/chat", AuthMiddleware(db, cfg.Cookie.Name, h.PrivateChats))

	// API Routes
	mux.HandleFunc("/api/", AuthMiddleware(db, cfg.Cookie.Name, protected.ServeHTTP))

	// Static Files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./web/static"))))

	// SPA - все остальные пути отдают index.html
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./web/static/index.html")
	})

	return mux
}

// --------------------------------------------------------------------|

// Запускает сервер
func StartServer(cfg *config.Config, db *sql.DB) {
	mux := RegisterRoutes(cfg, db)

	server := http.Server{
		Addr:    cfg.Addr(),
		Handler: mux,
	}

	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt, syscall.SIGTERM)
		<-sigint

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}
	}()

	log.Printf("🚀 Server is running on http://localhost%s", cfg.Addr())
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

// --------------------------------------------------------------------|
