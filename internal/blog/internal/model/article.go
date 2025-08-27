package model

import (
	"time"
)

type Article struct {
	ID           int64     `db:"id" json:"id"`
	UserID       int64     `db:"user_id" json:"user_id"`
	Title        string    `db:"title" json:"title"`
	Content      string    `db:"content" json:"content"`
	Summary      string    `db:"summary" json:"summary"`
	Tags         string    `db:"tags" json:"tags"`
	ViewCount    int64     `db:"view_count" json:"view_count"`
	LikeCount    int64     `db:"like_count" json:"like_count"`
	CommentCount int64     `db:"comment_count" json:"comment_count"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

type ArticleModel interface {
	Create(article *Article) error
	FindByID(id int64) (*Article, error)
	FindList(page, pageSize int64, keyword string, tags []string) ([]*Article, int64, error)
	Update(article *Article) error
	Delete(id int64) error
	IncrementViewCount(id int64) error
}
