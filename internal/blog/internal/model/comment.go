package model

import (
	"time"
)

type Comment struct {
	ID        int64     `db:"id" json:"id"`
	ArticleID int64     `db:"article_id" json:"article_id"`
	UserID    int64     `db:"user_id" json:"user_id"`
	Content   string    `db:"content" json:"content"`
	ParentID  int64     `db:"parent_id" json:"parent_id"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

type CommentModel interface {
	Create(comment *Comment) error
	FindByID(id int64) (*Comment, error)
	FindByArticleID(articleID int64, page, pageSize int64) ([]*Comment, int64, error)
	Update(comment *Comment) error
	Delete(id int64) error
}
