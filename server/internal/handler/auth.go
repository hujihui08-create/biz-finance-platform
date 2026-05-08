package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"biz-finance-platform/server/internal/middleware"
	"biz-finance-platform/server/internal/service"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	authService *service.AuthService
}

// NewAuthHandler 创建认证处理器实例
func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// RefreshTokenRequest 刷新 Token 请求
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// RegisterPublicRoutes 注册公开认证路由（不需要 JWT 认证）
func (h *AuthHandler) RegisterPublicRoutes(r *gin.RouterGroup) {
	auth := r.Group("/auth")
	{
		auth.POST("/login", h.Login)
		auth.POST("/refresh", h.RefreshToken)
	}
}

// RegisterProtectedRoutes 注册需要认证的认证路由
func (h *AuthHandler) RegisterProtectedRoutes(r *gin.RouterGroup) {
	auth := r.Group("/auth")
	{
		auth.GET("/profile", h.GetProfile)
	}
}

// Login 用户登录
// @Summary 用户登录
// @Description 使用用户名和密码登录，返回 JWT Token
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body service.LoginRequest true "登录请求参数"
// @Success 200 {object} middleware.Response{data=service.LoginResponse} "登录成功"
// @Failure 400 {object} middleware.Response "请求参数错误"
// @Failure 401 {object} middleware.Response "用户名或密码错误"
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.BadRequest(c, "invalid request parameters")
		return
	}

	resp, err := h.authService.Login(&req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidCredentials):
			middleware.Unauthorized(c, "invalid username or password")
		case errors.Is(err, service.ErrUserDisabled):
			middleware.ErrorWithHTTPStatus(c, http.StatusForbidden, middleware.CodeForbidden, "user is disabled")
		default:
			middleware.InternalError(c, "login failed")
		}
		return
	}

	middleware.Success(c, resp)
}

// RefreshToken 刷新 Token
// @Summary 刷新 Token
// @Description 使用 Refresh Token 获取新的 JWT Token
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body RefreshTokenRequest true "刷新 Token 请求参数"
// @Success 200 {object} middleware.Response{data=service.LoginResponse} "刷新成功"
// @Failure 400 {object} middleware.Response "请求参数错误"
// @Failure 401 {object} middleware.Response "Token 无效或已过期"
// @Router /api/v1/auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.BadRequest(c, "invalid request parameters")
		return
	}

	resp, err := h.authService.RefreshToken(req.RefreshToken)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrUserNotFound):
			middleware.Unauthorized(c, "user not found")
		case errors.Is(err, service.ErrUserDisabled):
			middleware.ErrorWithHTTPStatus(c, http.StatusForbidden, middleware.CodeForbidden, "user is disabled")
		default:
			middleware.Unauthorized(c, "invalid or expired token")
		}
		return
	}

	middleware.Success(c, resp)
}

// GetProfile 获取当前用户信息
// @Summary 获取当前用户信息
// @Description 获取当前登录用户的详细信息
// @Tags 认证
// @Produce json
// @Security Bearer
// @Success 200 {object} middleware.Response{data=model.UserInfo} "获取成功"
// @Failure 401 {object} middleware.Response "未授权"
// @Router /api/v1/auth/profile [get]
func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		middleware.Unauthorized(c, "unauthorized")
		return
	}

	tenantID := middleware.GetTenantID(c)
	userInfo, err := h.authService.GetProfile(userID, tenantID)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			middleware.NotFound(c, "user not found")
			return
		}
		middleware.InternalError(c, "failed to get profile")
		return
	}

	middleware.Success(c, userInfo)
}
