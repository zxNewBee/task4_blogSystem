package model

import (
	"time"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type defaultUserModel struct {
	conn sqlx.SqlConn
}

func NewUserModel(conn sqlx.SqlConn) UserModel {
	return &defaultUserModel{
		conn: conn,
	}
}

func (m *defaultUserModel) Create(user *User) error {
	query := `INSERT INTO users (username, password, email, nickname, avatar, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`
	result, err := m.conn.Exec(query, user.Username, user.Password, user.Email, user.Nickname, user.Avatar, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return err
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	
	user.ID = id
	return nil
}

func (m *defaultUserModel) FindByID(id int64) (*User, error) {
	query := `SELECT id, username, password, email, nickname, avatar, created_at, updated_at FROM users WHERE id = ?`
	var user User
	err := m.conn.QueryRow(&user, query, id)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (m *defaultUserModel) FindByUsername(username string) (*User, error) {
	query := `SELECT id, username, password, email, nickname, avatar, created_at, updated_at FROM users WHERE username = ?`
	var user User
	err := m.conn.QueryRow(&user, query, username)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (m *defaultUserModel) FindByEmail(email string) (*User, error) {
	query := `SELECT id, username, password, email, nickname, avatar, created_at, updated_at FROM users WHERE email = ?`
	var user User
	err := m.conn.QueryRow(&user, query, email)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (m *defaultUserModel) Update(user *User) error {
	query := `UPDATE users SET username = ?, email = ?, nickname = ?, avatar = ?, updated_at = ? WHERE id = ?`
	_, err := m.conn.Exec(query, user.Username, user.Email, user.Nickname, user.Avatar, time.Now(), user.ID)
	return err
}

func (m *defaultUserModel) Delete(id int64) error {
	query := `DELETE FROM users WHERE id = ?`
	_, err := m.conn.Exec(query, id)
	return err
}
