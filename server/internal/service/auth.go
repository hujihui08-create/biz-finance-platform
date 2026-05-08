package service

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"biz-finance-platform/server/internal/model"
	"biz-finance-platform/server/pkg/bcrypt"
	"biz-finance-platform/server/pkg/jwt"
)

var (
	// ErrInvalidCredentials 用户名或密码错误
	ErrInvalidCredentials = errors.New("invalid username or password")
	// ErrUserDisabled 用户已被禁用
	ErrUserDisabled = errors.New("user is disabled")
	// ErrUserNotFound 用户不存在
	ErrUserNotFound = errors.New("user not found")
)

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token        string          `json:"token"`
	RefreshToken string          `json:"refresh_token"`
	ExpiresIn    int64           `json:"expires_in"`
	User         *model.UserInfo `json:"user"`
}

// AuthService 认证服务
type AuthService struct {
	db *gorm.DB
}

// NewAuthService 创建认证服务实例
func NewAuthService(db *gorm.DB) *AuthService {
	return &AuthService{db: db}
}

// Login 用户登录
func (s *AuthService) Login(req *LoginRequest) (*LoginResponse, error) {
	// 查询用户
	var user model.User
	if err := s.db.Where("username = ?", req.Username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	// 校验用户状态
	if user.Status != 1 {
		return nil, ErrUserDisabled
	}

	// 校验密码
	if !bcrypt.CheckPassword(req.Password, user.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	// 更新最后登录时间
	now := time.Now()
	if err := s.db.Model(&user).Update("last_login_at", now).Error; err != nil {
		// 登录时间更新失败不影响登录流程，仅记录日志
		// 实际项目中可添加日志记录
	}

	// 生成 JWT Token（roles 暂时为空，后续从角色关联表获取）
	token, err := jwt.GenerateToken(user.ID, user.TenantID, user.Username, []string{})
	if err != nil {
		return nil, err
	}

	// 生成 Refresh Token（复用 JWT 生成逻辑，实际项目中可单独配置更长有效期）
	refreshToken, err := jwt.GenerateToken(user.ID, user.TenantID, user.Username, []string{})
	if err != nil {
		return nil, err
	}

	// 获取 Token 剩余有效时间
	remaining, err := jwt.GetTokenRemainingTime(token)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		Token:        token,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(remaining.Seconds()),
		User:         user.ToUserInfo(),
	}, nil
}

// RefreshToken 刷新 Token
func (s *AuthService) RefreshToken(tokenString string) (*LoginResponse, error) {
	// 解析并验证原 Token
	claims, err := jwt.ParseToken(tokenString)
	if err != nil {
		return nil, err
	}

	// 查询用户是否存在且启用（带租户隔离）
	var user model.User
	if err := s.db.Where("id = ? AND tenant_id = ?", claims.UserID, claims.TenantID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	if user.Status != 1 {
		return nil, ErrUserDisabled
	}

	// 生成新 Token
	newToken, err := jwt.GenerateToken(user.ID, user.TenantID, user.Username, claims.Roles)
	if err != nil {
		return nil, err
	}

	// 生成新 Refresh Token
	newRefreshToken, err := jwt.GenerateToken(user.ID, user.TenantID, user.Username, claims.Roles)
	if err != nil {
		return nil, err
	}

	// 获取新 Token 剩余有效时间
	remaining, err := jwt.GetTokenRemainingTime(newToken)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		Token:        newToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    int64(remaining.Seconds()),
		User:         user.ToUserInfo(),
	}, nil
}

// GetProfile 获取用户信息（带租户隔离）
func (s *AuthService) GetProfile(userID uint64, tenantID uint64) (*model.UserInfo, error) {
	var user model.User
	if err := s.db.Where("id = ? AND tenant_id = ?", userID, tenantID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return user.ToUserInfo(), nil
}
