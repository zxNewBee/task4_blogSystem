package services

import (
	"errors"

	"GoProject/blogSystem/auth"
	datalib "GoProject/blogSystem/dataLib"

	"gorm.io/gorm"
)

type UserService struct {
	db *gorm.DB
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

// RegisterRequest 用户注册请求
type RegisterRequest struct {
	UserName string `json:"userName" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	Email    string `json:"email" binding:"required,email"`
}

// LoginRequest 用户登录请求
type LoginRequest struct {
	Username string `json:"userName" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Register 用户注册
func (s *UserService) Register(req RegisterRequest) error {
	// 检查用户名是否已存在
	var existingUser datalib.User
	if err := s.db.Where("user_name = ?", req.UserName).First(&existingUser).Error; err == nil {
		return errors.New("用户名已存在")
	}

	// 检查邮箱是否已存在
	if err := s.db.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		return errors.New("邮箱已存在")
	}

	// 加密密码
	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		return err
	}

	// 创建新用户
	user := datalib.User{
		UserName: req.UserName,
		Password: hashedPassword,
		Email:    req.Email,
	}

	return s.db.Create(&user).Error
}

// Login 用户登录
func (s *UserService) Login(req LoginRequest) (string, error) {
	// 查找用户
	var user datalib.User
	if err := s.db.Where("user_name = ?", req.Username).First(&user).Error; err != nil {
		return "", errors.New("用户名或密码错误")
	}

	// 验证密码
	if !auth.CheckPassword(req.Password, user.Password) {
		return "", errors.New("用户名或密码错误")
	}

	// 生成JWT token
	token, err := auth.GenerateToken(user)
	if err != nil {
		return "", err
	}

	return token, nil
}

// GetUserByID 根据ID获取用户信息
func (s *UserService) GetUserByID(userID int) (*datalib.User, error) {
	var user datalib.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
