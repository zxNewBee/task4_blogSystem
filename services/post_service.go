package services

import (
	"errors"

	datalib "GoProject/blogSystem/dataLib"

	"gorm.io/gorm"
)

type PostService struct {
	db *gorm.DB
}

func NewPostService(db *gorm.DB) *PostService {
	return &PostService{db: db}
}

type CreatePostRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}

type UpdatePostRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

func (s *PostService) CreatePost(userID int, req CreatePostRequest) (*datalib.Post, error) {
	post := &datalib.Post{
		Title:   req.Title,
		Content: req.Content,
		UserId:  userID,
	}
	if err := s.db.Create(post).Error; err != nil {
		return nil, err
	}
	return post, nil
}

func (s *PostService) GetAllPosts() ([]datalib.Post, error) {
	var posts []datalib.Post
	if err := s.db.Order("id DESC").Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}

func (s *PostService) GetPostByID(id int) (*datalib.Post, error) {
	var post datalib.Post
	if err := s.db.First(&post, id).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

func (s *PostService) UpdatePost(id int, userID int, req UpdatePostRequest) (*datalib.Post, error) {
	var post datalib.Post
	if err := s.db.First(&post, id).Error; err != nil {
		return nil, err
	}
	if post.UserId != userID {
		return nil, errors.New("无权限操作")
	}
	updates := map[string]interface{}{}
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Content != "" {
		updates["content"] = req.Content
	}
	if len(updates) == 0 {
		return &post, nil
	}
	if err := s.db.Model(&post).Updates(updates).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

func (s *PostService) DeletePost(id int, userID int) error {
	var post datalib.Post
	if err := s.db.First(&post, id).Error; err != nil {
		return err
	}
	if post.UserId != userID {
		return errors.New("无权限操作")
	}
	return s.db.Delete(&post).Error
}
