package models

import (
	"time"
)

// --------------------------------------------------------------------|

type ContextKey string

const UserIDKey ContextKey = "user_id"

// --------------------------------------------------------------------|

type User struct {
	ID           int    `json:"id,omitempty"`
	Nickname     string `json:"nickname"`
	FirstName    string `json:"first_name,omitempty"`
	LastName     string `json:"last_name,omitempty"`
	Age          int    `json:"age,omitempty"`
	Gender       string `json:"gender,omitempty"`
	Email        string `json:"email,omitempty"`
	Password     string `json:"password,omitempty"`
	PasswordHash string `json:"-"`
	IsOnline     bool   `json:"is_online"`
}

// --------------------------------------------------------------------|

type LoginUser struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

// --------------------------------------------------------------------|

type Post struct {
	ID           int       `json:"id"`
	Title        string    `json:"title"`
	Content      string    `json:"content"`
	CreatedAt    time.Time `json:"-"`
	CreatedAtStr string    `json:"created_at_str"`

	User           User       `json:"user"`
	Comments       []Comment  `json:"comment,omitempty"`
	Categories     []Category `json:"category"`
	CountReactions `json:"reactions"`
}

// --------------------------------------------------------------------|

type Comment struct {
	ID           int       `json:"id"`
	PostID       int       `json:"post_id"`
	Content      string    `json:"content"`
	CreatedAt    time.Time `json:"-"`
	CreatedAtStr string    `json:"created_at_str"`

	User           User `json:"user"`
	CountReactions `json:"reactions"`
}

// --------------------------------------------------------------------|

type CountReactions struct {
	LikesCount    int `json:"likes_count"`
	DislikesCount int `json:"dislikes_count"`
	LikeStatus    int `json:"like_status"` // 1 = лайк, -1 = дизлайк, 0 = нету
}

// --------------------------------------------------------------------|

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// --------------------------------------------------------------------|

type Like struct {
	UserID     int
	TargetType string `json:"target_type"`
	TargetID   int
	IsLike     bool
	Reaction   string `json:"reaction"`
}

// --------------------------------------------------------------------|

type AuthorizedUser struct {
	UserID    int       `json:"id"`
	UUID      string    `json:"uuid"`
	ExpiresAt time.Time `json:"expires_at"`
	Nickname  string    `json:"nickname"`
}

// --------------------------------------------------------------------|

type Message struct {
	ID            int       `json:"id"`
	Type          string    `json:"type"`
	SenderID      int       `json:"sender_id,omitempty"`
	SenderName    string    `json:"sender"`
	RecipientID   int       `json:"recipient_id,omitempty"`
	RecipientName string    `json:"recipient"`
	Content       string    `json:"content"`
	CreatedAt     time.Time `json:"-"`
	CreatedAtStr  string    `json:"created_at_str"`
	IsTyping      bool      `json:"is_typing"`
}

// --------------------------------------------------------------------|

type Dialog struct {
	User1              int       `json:"-"`
	User2              int       `json:"-"`
	LastMessage        string    `json:"last_message,omitempty"`
	LastMessageTime    time.Time `json:"-"`
	LastMessageTimeStr string    `json:"last_message_time_str,omitempty"`
}

// --------------------------------------------------------------------|

type UserWithDialog struct {
	User      User   `json:"user"`
	HasDialog bool   `json:"has_dialog"`
	Dialog    Dialog `json:"dialog"`
}

// --------------------------------------------------------------------|
