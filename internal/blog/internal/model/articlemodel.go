package model

import (
	"fmt"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type defaultArticleModel struct {
	conn sqlx.SqlConn
}

func NewArticleModel(conn sqlx.SqlConn) ArticleModel {
	return &defaultArticleModel{
		conn: conn,
	}
}

func (m *defaultArticleModel) Create(article *Article) error {
	fmt.Printf("DEBUG: ArticleModel.Create called with article: %+v\n", article)

	query := `INSERT INTO articles (user_id, title, content, summary, tags, view_count, like_count, comment_count, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	fmt.Printf("DEBUG: SQL Query: %s\n", query)
	fmt.Printf("DEBUG: Parameters: UserID=%d, Title=%s, Content=%s, Summary=%s, Tags=%s, ViewCount=%d, LikeCount=%d, CommentCount=%d, CreatedAt=%v, UpdatedAt=%v\n",
		article.UserID, article.Title, article.Content, article.Summary, article.Tags, article.ViewCount, article.LikeCount, article.CommentCount, article.CreatedAt, article.UpdatedAt)

	result, err := m.conn.Exec(query, article.UserID, article.Title, article.Content, article.Summary, article.Tags, article.ViewCount, article.LikeCount, article.CommentCount, article.CreatedAt, article.UpdatedAt)
	if err != nil {
		fmt.Printf("DEBUG: Database Exec error: %v\n", err)
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		fmt.Printf("DEBUG: LastInsertId error: %v\n", err)
		return err
	}

	article.ID = id
	fmt.Printf("DEBUG: Article created successfully with ID: %d\n", id)
	return nil
}

func (m *defaultArticleModel) FindByID(id int64) (*Article, error) {
	query := `SELECT id, user_id, title, content, summary, tags, view_count, like_count, comment_count, created_at, updated_at FROM articles WHERE id = ?`
	var article Article
	err := m.conn.QueryRow(&article, query, id)
	if err != nil {
		return nil, err
	}
	return &article, nil
}

func (m *defaultArticleModel) FindList(page, pageSize int64, keyword string, tags []string) ([]*Article, int64, error) {
	whereClause := "WHERE 1=1"
	args := []interface{}{}

	if keyword != "" {
		whereClause += " AND (title LIKE ? OR content LIKE ?)"
		args = append(args, "%"+keyword+"%", "%"+keyword+"%")
	}

	if len(tags) > 0 {
		tagConditions := make([]string, len(tags))
		for i, tag := range tags {
			tagConditions[i] = "tags LIKE ?"
			args = append(args, "%"+tag+"%")
		}
		whereClause += " AND (" + strings.Join(tagConditions, " OR ") + ")"
	}

	// 获取总数
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM articles %s", whereClause)
	var total int64
	err := m.conn.QueryRow(&total, countQuery, args...)
	if err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	offset := (page - 1) * pageSize
	query := fmt.Sprintf("SELECT id, user_id, title, content, summary, tags, view_count, like_count, comment_count, created_at, updated_at FROM articles %s ORDER BY created_at DESC LIMIT ? OFFSET ?", whereClause)
	args = append(args, pageSize, offset)

	var articles []*Article
	err = m.conn.QueryRows(&articles, query, args...)
	if err != nil {
		return nil, 0, err
	}

	return articles, total, nil
}

func (m *defaultArticleModel) Update(article *Article) error {
	query := `UPDATE articles SET title = ?, content = ?, summary = ?, tags = ?, updated_at = ? WHERE id = ?`
	_, err := m.conn.Exec(query, article.Title, article.Content, article.Summary, article.Tags, time.Now(), article.ID)
	return err
}

func (m *defaultArticleModel) Delete(id int64) error {
	query := `DELETE FROM articles WHERE id = ?`
	_, err := m.conn.Exec(query, id)
	return err
}

func (m *defaultArticleModel) IncrementViewCount(id int64) error {
	query := `UPDATE articles SET view_count = view_count + 1 WHERE id = ?`
	_, err := m.conn.Exec(query, id)
	return err
}
