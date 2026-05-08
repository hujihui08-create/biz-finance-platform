package middleware

import (
	"github.com/gin-gonic/gin"
)

// Role 定义系统角色常量
const (
	RoleSuperAdmin = "super_admin" // 超级管理员，跨租户
	RoleAdmin      = "admin"       // 租户管理员
	RoleManager    = "manager"     // 经理
	RoleAccountant = "accountant"  // 会计
	RoleViewer     = "viewer"      // 只读用户
)

// RBACMiddleware 角色权限中间件（基础框架，占位实现）
// requiredRoles: 允许访问的角色列表，满足其一即可
func RBACMiddleware(requiredRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRoles := GetRoles(c)
		if len(userRoles) == 0 {
			Forbidden(c, "insufficient permissions")
			c.Abort()
			return
		}

		// 超级管理员拥有所有权限
		for _, role := range userRoles {
			if role == RoleSuperAdmin {
				c.Next()
				return
			}
		}

		// 检查是否拥有所需角色之一
		for _, required := range requiredRoles {
			for _, userRole := range userRoles {
				if userRole == required {
					c.Next()
					return
				}
			}
		}

		Forbidden(c, "insufficient permissions")
		c.Abort()
	}
}

// HasRole 检查用户是否拥有指定角色（满足其一即可）
func HasRole(c *gin.Context, roles ...string) bool {
	userRoles := GetRoles(c)
	for _, role := range roles {
		for _, userRole := range userRoles {
			if userRole == role {
				return true
			}
		}
	}
	return false
}

// IsSuperAdmin 检查是否为超级管理员
func IsSuperAdmin(c *gin.Context) bool {
	return HasRole(c, RoleSuperAdmin)
}

// IsAdmin 检查是否为管理员（含超级管理员）
func IsAdmin(c *gin.Context) bool {
	return HasRole(c, RoleSuperAdmin, RoleAdmin)
}
