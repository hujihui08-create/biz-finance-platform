package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"biz-finance-platform/server/pkg/jwt"
)

// ContextKey 定义 Gin Context 中的键
type ContextKey string

const (
	// ContextKeyUserID 用户 ID
	ContextKeyUserID ContextKey = "userId"
	// ContextKeyTenantID 租户 ID
	ContextKeyTenantID ContextKey = "tenantId"
	// ContextKeyRoles 用户角色列表
	ContextKeyRoles ContextKey = "roles"
	// ContextKeyUsername 用户名
	ContextKeyUsername ContextKey = "username"
)

// AuthMiddleware JWT 认证中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			Unauthorized(c, "missing authorization header")
			c.Abort()
			return
		}

		// 提取 Bearer Token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			Unauthorized(c, "invalid authorization header format")
			c.Abort()
			return
		}

		tokenString := parts[1]

		// 解析 Token
		claims, err := jwt.ParseToken(tokenString)
		if err != nil {
			Unauthorized(c, "invalid or expired token")
			c.Abort()
			return
		}

		// 将用户信息注入 Gin Context
		c.Set(string(ContextKeyUserID), claims.UserID)
		c.Set(string(ContextKeyTenantID), claims.TenantID)
		c.Set(string(ContextKeyRoles), claims.Roles)
		c.Set(string(ContextKeyUsername), claims.Username)

		c.Next()
	}
}

// GetUserID 从 Context 获取用户 ID
func GetUserID(c *gin.Context) uint64 {
	val, exists := c.Get(string(ContextKeyUserID))
	if !exists {
		return 0
	}
	if id, ok := val.(uint64); ok {
		return id
	}
	if id, ok := val.(float64); ok {
		return uint64(id)
	}
	return 0
}

// GetTenantID 从 Context 获取租户 ID
func GetTenantID(c *gin.Context) uint64 {
	val, exists := c.Get(string(ContextKeyTenantID))
	if !exists {
		return 0
	}
	if id, ok := val.(uint64); ok {
		return id
	}
	if id, ok := val.(float64); ok {
		return uint64(id)
	}
	return 0
}

// GetRoles 从 Context 获取用户角色列表
func GetRoles(c *gin.Context) []string {
	val, exists := c.Get(string(ContextKeyRoles))
	if !exists {
		return nil
	}
	if roles, ok := val.([]string); ok {
		return roles
	}
	return nil
}

// GetUsername 从 Context 获取用户名
func GetUsername(c *gin.Context) string {
	val, exists := c.Get(string(ContextKeyUsername))
	if !exists {
		return ""
	}
	if username, ok := val.(string); ok {
		return username
	}
	return ""
}

// OptionalAuthMiddleware 可选认证中间件（不强制要求登录，但会解析 Token 如果有的话）
func OptionalAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.Next()
			return
		}

		tokenString := parts[1]
		claims, err := jwt.ParseToken(tokenString)
		if err != nil {
			c.Next()
			return
		}

		c.Set(string(ContextKeyUserID), claims.UserID)
		c.Set(string(ContextKeyTenantID), claims.TenantID)
		c.Set(string(ContextKeyRoles), claims.Roles)
		c.Set(string(ContextKeyUsername), claims.Username)

		c.Next()
	}
}
