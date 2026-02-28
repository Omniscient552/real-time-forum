# Real-Time Forum

### Description
This project is a real-time forum application developed as an upgraded version of a previous forum project. It includes user registration and login, post creation with categories and comments, likes/dislikes, and real-time private messaging using WebSockets. The application is built as a single-page application (SPA) with a Go backend for handling data, authentication, and WebSockets, and JavaScript for frontend interactions. SQLite is used for data storage.

The forum emphasizes real-time features: online/offline user status, live message updates without page refresh, and efficient message loading (with throttling for scrolling).

### Features
- **Authentication**: User registration (nickname, age, gender, first/last name, email, password), login (via nickname/email and password), logout.
- **Posts and Comments**: Create posts with categories, add comments, view feeds (all posts, my posts, liked posts).
- **Reactions**: Like/dislike posts and comments.
- **Real-Time Chat**: Private messaging with online/offline indicators, message history loading (10 messages at a time with scroll throttling), real-time notifications via WebSockets.
- **UI/UX**: Single-page app with dynamic routing, notifications, and responsive design.

### Requirements
- Go 1.24 or higher
- SQLite3
- Web browser (for frontend)

Allowed packages:
- Standard Go packages
- Gorilla WebSocket
- github.com/mattn/go-sqlite3
- golang.org/x/crypto/bcrypt
- github.com/google/uuid

No frontend frameworks/libraries (JS only).

### Installation
1. Clone the repository:
    ```bash
    git clone https://github.com/Omniscient552/real-time-forum.git
    cd real-time-forum/
    ```
2. Install Go dependencies:
    ```bash
    go mod tidy
    ```
3. Ensure the configuration file `configs/config.json` is set up (e.g., DB path, port, cookie settings).
4. Database migrations are applied automatically on startup.

### Running the Application
1. Start the server: 
    ```bash
    go run cmd/forum/main.go
    ```
2. Open in browser: `http://localhost:8080` (or the port specified in config).
3. Register or login to access the forum.

### Project Structure 
    ```bash 
    forum/
    ├── cmd/
    │   └── forum/
    │       └── main.go                # Entry point
    ├── internal/
    │   ├── app/
    │   │   └── app.go                 # Application bootstrap
    │   ├── config/
    │   │   └── config.go              # Config loading
    │   ├── database/
    │   │   └── database.go            # DB connection and migrations
    │   ├── errs/
    │   │   └── error.go               # Custom errors
    │   ├── models/
    │   │   └── models.go              # Data models
    │   ├── repos/                     # Database repositories
    │   │   ├── users_repo.go
    │   │   ├── sessions_repo.go
    │   │   ├── posts_repo.go
    │   │   ├── comments_repo.go
    │   │   ├── likes_repo.go
    │   │   ├── messages_repo.go
    │   │   ├── dialogs_repo.go
    │   │   └── categories_repo.go
    │   ├── services/                  # Business logic services
    │   │   ├── auth_service.go
    │   │   ├── user_service.go
    │   │   ├── chat_service.go
    │   │   ├── dialog_service.go
    │   │   ├── category_service.go
    │   │   ├── post_service.go
    │   │   ├── comment_service.go
    │   │   ├── like_service.go
    │   │   └── message_service.go
    │   ├── transport/
    │   │   ├── http/                  # HTTP handlers and routing
    │   │   │   ├── handlers/          # Specific handlers
    │   │   │   │   ├── auth.go
    │   │   │   │   ├── category.go
    │   │   │   │   ├── chat.go
    │   │   │   │   ├── comment.go
    │   │   │   │   ├── like.go
    │   │   │   │   ├── messages.go
    │   │   │   │   ├── post.go
    │   │   │   │   ├── user.go
    │   │   │   │   └── utils.go
    │   │   │   ├── routes.go          # Routing setup
    │   │   │   └── middleware.go      # Authentication middleware
    │   │   └── ws/                    # WebSocket handling
    │   │       ├── hub.go             # WebSocket hub
    │   │       └── client.go          # WebSocket client
    │   └── utils/                     # Utilities
    │       ├── helpers.go
    │       └── validators.go
    ├── web/
    │   └── static/                    # Static files (frontend)
    │       ├── index.html             # Single HTML page
    │       ├── styles/
    │       │   └── styles.css         # CSS styles
    │       └── js/                    # JavaScript files
    │           ├── api.js
    │           ├── app.js
    │           ├── router.js
    │           ├── state.js
    │           ├── ws.js
    │           └── ui/
    │               ├── auth.js
    │               ├── chat.js
    │               ├── posts.js
    │               └── notifications.js
    ├── migrations/
    │   └── 001_init.sql               # Database schema migration
    ├── configs/
    │   └── config.json                # Application config
    ├── .gitignore
    ├── LICENSE
    ├── go.mod
    ├── go.sum
    └── README.md
    ```

### Technologies Used
- **Backend**: Go, Gorilla WebSocket, SQLite3, bcrypt for hashing, UUID for sessions.
- **Frontend**: JavaScript, HTML, CSS.
- **Real-Time**: WebSockets for chat and user status.
- **Database**: SQLite with custom repositories and services.

### License
This project is licensed under the MIT License. See the LICENSE file for details.

### Author
- Maintainer: Omniscient552.