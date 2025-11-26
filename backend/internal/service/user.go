package service

import (
	"aichatmgnt/config"
	"aichatmgnt/internal/models"
	"aichatmgnt/internal/repository"
	"aichatmgnt/pkg/utils"
	"errors"
	"time"

	_ "golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo      *repository.UserRepository
	jwtConfig config.JWTConfig
}

func NewUserService(repo *repository.UserRepository, jwtConfig config.JWTConfig) *UserService {
	return &UserService{
		repo:      repo,
		jwtConfig: jwtConfig,
	}
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=6"`
	Email    string `json:"email" binding:"email"`
	Phone    string `json:"phone"`
}

type LoginResponse struct {
	Token    string      `json:"token"`
	User     models.User `json:"user"`
	ExpireAt int64       `json:"expire_at"`
}

type UserUpdateRequest struct {
	Email  string `json:"email"`
	Phone  string `json:"phone"`
	Avatar string `json:"avatar"`
}

type PasswordChangeRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

func (s *UserService) Login(req *LoginRequest) (*LoginResponse, error) {
	// 查找用户
	user, err := s.repo.GetByUsername(req.Username)
	if err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 验证密码
	if !utils.CheckPassword(req.Password, user.Password) {
		return nil, errors.New("用户名或密码错误")
	}

	// 检查用户状态
	if user.Status != "active" {
		return nil, errors.New("用户已被禁用")
	}

	// 更新最后登录时间
    s.repo.UpdateLastLogin(uint(user.ID))

	// 生成JWT token
    token, err := utils.GenerateJWTToken(uint(user.ID), user.Username, user.Role, s.jwtConfig.Secret, s.jwtConfig.ExpireHours)
	if err != nil {
		return nil, errors.New("生成token失败")
	}

	// 清除密码
	user.Password = ""

	return &LoginResponse{
		Token:    token,
		User:     *user,
		ExpireAt: time.Now().Add(time.Hour * time.Duration(s.jwtConfig.ExpireHours)).Unix(),
	}, nil
}

func (s *UserService) Register(req *RegisterRequest) (*models.User, error) {
	// 检查用户名是否存在
	exists, err := s.repo.ExistsByUsername(req.Username)
	if err != nil {
		return nil, errors.New("检查用户名失败")
	}
	if exists {
		return nil, errors.New("用户名已存在")
	}

	// 检查邮箱是否存在
	if req.Email != "" {
		exists, err = s.repo.ExistsByEmail(req.Email)
		if err != nil {
			return nil, errors.New("检查邮箱失败")
		}
		if exists {
			return nil, errors.New("邮箱已存在")
		}
	}

	// 加密密码
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, errors.New("密码加密失败")
	}

	// 创建用户
	user := &models.User{
		Username: req.Username,
		Password: hashedPassword,
		Email:    req.Email,
		Phone:    req.Phone,
		Role:     "user",
		Status:   "active",
	}

	err = s.repo.Create(user)
	if err != nil {
		return nil, errors.New("创建用户失败")
	}

	// 清除密码
	user.Password = ""

	return user, nil
}

func (s *UserService) GetByID(id uint) (*models.User, error) {
	user, err := s.repo.GetByID(id)
	if err != nil {
		return nil, errors.New("用户不存在")
	}
	// 清除密码
	user.Password = ""
	return user, nil
}

func (s *UserService) Update(id uint, req *UserUpdateRequest) error {
	user, err := s.repo.GetByID(id)
	if err != nil {
		return errors.New("用户不存在")
	}

	// 检查邮箱是否被其他用户使用
	if req.Email != "" && req.Email != user.Email {
		exists, err := s.repo.ExistsByEmail(req.Email)
		if err != nil {
			return errors.New("检查邮箱失败")
		}
		if exists {
			return errors.New("邮箱已被其他用户使用")
		}
		user.Email = req.Email
	}

	user.Phone = req.Phone
	user.Avatar = req.Avatar

	return s.repo.Update(user)
}

func (s *UserService) ChangePassword(id uint, req *PasswordChangeRequest) error {
	user, err := s.repo.GetByID(id)
	if err != nil {
		return errors.New("用户不存在")
	}

	// 验证旧密码
	if !utils.CheckPassword(req.OldPassword, user.Password) {
		return errors.New("原密码错误")
	}

	// 加密新密码
	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return errors.New("密码加密失败")
	}

	user.Password = hashedPassword
	return s.repo.Update(user)
}

func (s *UserService) List(page, pageSize int) ([]models.User, int64, error) {
	users, total, err := s.repo.List(page, pageSize)
	if err != nil {
		return nil, 0, errors.New("获取用户列表失败")
	}

	// 清除密码
	for i := range users {
		users[i].Password = ""
	}

	return users, total, nil
}

func (s *UserService) Delete(id uint) error {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return errors.New("用户不存在")
	}

	return s.repo.Delete(id)
}
