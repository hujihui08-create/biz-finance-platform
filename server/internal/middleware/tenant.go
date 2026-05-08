package middleware

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// TenantMiddleware 多租户中间件
// 确保请求中已包含租户信息（通常由 AuthMiddleware 注入）
func TenantMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := GetTenantID(c)
		if tenantID == 0 {
			// 未认证或租户ID为空，视业务需求决定是否拦截
			// 这里仅做检查，不强制拦截（由 AuthMiddleware 负责认证）
			c.Next()
			return
		}

		c.Next()
	}
}

// TenantScope GORM Scope，自动注入 tenant_id 过滤条件
// 用法: db.Scopes(middleware.TenantScope(c)).Find(&items)
func TenantScope(c *gin.Context) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		tenantID := GetTenantID(c)
		if tenantID == 0 {
			return db
		}
		return db.Where("tenant_id = ?", tenantID)
	}
}

// TenantScopeByID 通过指定 tenantID 创建 GORM Scope
// 用于后台任务等非 HTTP 上下文场景
func TenantScopeByID(tenantID uint64) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if tenantID == 0 {
			return db
		}
		return db.Where("tenant_id = ?", tenantID)
	}
}

// SetTenantID 手动设置租户 ID 到 Context（用于测试或特殊场景）
func SetTenantID(c *gin.Context, tenantID uint64) {
	c.Set(string(ContextKeyTenantID), tenantID)
}
