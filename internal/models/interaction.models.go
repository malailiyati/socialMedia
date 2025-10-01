package models

import "time"

type Like struct {
	UserID    int       `json:"user_id"`
	PostID    int       `json:"post_id"`
	CreatedAt time.Time `json:"created_at"`
}

type Comment struct {
	ID        int       `json:"id"`
	PostID    int       `json:"post_id"`
	UserID    int       `json:"user_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type InteractionRequest struct {
	PostID  int    `form:"post_id" binding:"required"`
	Like    bool   `form:"like"`
	Comment string `form:"comment"`
}
