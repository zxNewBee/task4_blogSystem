package model

import (
	"time"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type defaultCommentModel struct {
	conn sqlx.SqlConn
}

func NewCommentModel(conn sqlx.SqlConn) CommentModel {
	return &defaultCommentModel{
		conn: conn,
	}
}

func (m *defaultCommentModel) Create(comment *Comment) error {
	query := `INSERT INTO comments (article_id, user_id, content, parent_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`
	result, err := m.conn.Exec(query, comment.ArticleID, comment.UserID, comment.Content, comment.ParentID, comment.CreatedAt, comment.UpdatedAt)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	comment.ID = id
	return nil
}

func (m *defaultCommentModel) FindByID(id int64) (*Comment, error) {
	query := `SELECT id, article_id, user_id, content, parent_id, created_at, updated_at FROM comments WHERE id = ?`
	var comment Comment
	err := m.conn.QueryRow(&comment, query, id)
	if err != nil {
		return nil, err
	}
	return &comment, nil
}

func (m *defaultCommentModel) FindByArticleID(articleID int64, page, pageSize int64) ([]*Comment, int64, error) {
	// 获取总数
	countQuery := `SELECT COUNT(*) FROM comments WHERE article_id = ?`
	var total int64
	err := m.conn.QueryRow(&total, countQuery, articleID)
	if err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	offset := (page - 1) * pageSize
	query := `SELECT id, article_id, user_id, content, parent_id, created_at, updated_at FROM comments WHERE article_id = ? ORDER BY created_at ASC LIMIT ? OFFSET ?`

	var comments []*Comment
	err = m.conn.QueryRows(&comments, query, articleID, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}

	return comments, total, nil
}

func (m *defaultCommentModel) Update(comment *Comment) error {
	query := `UPDATE comments SET content = ?, updated_at = ? WHERE id = ?`
	_, err := m.conn.Exec(query, comment.Content, time.Now(), comment.ID)
	return err
}

func (m *defaultCommentModel) Delete(id int64) error {
	query := `DELETE FROM comments WHERE id = ?`
	_, err := m.conn.Exec(query, id)
	return err
}
