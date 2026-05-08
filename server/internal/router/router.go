package router

import (
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"biz-finance-platform/server/internal/handler"
	"biz-finance-platform/server/internal/middleware"
	"biz-finance-platform/server/internal/service"
)

// Dependencies 路由依赖项
type Dependencies struct {
	AuthService *service.AuthService
}

// Setup 初始化并注册所有路由
func Setup(r *gin.Engine, deps *Dependencies) {
	// 1. Swagger 文档路由
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 2. 健康检查（统一响应格式）
	r.GET("/health", func(c *gin.Context) {
		middleware.Success(c, gin.H{
			"status":    "ok",
			"timestamp": time.Now().Unix(),
		})
	})

	// 3. API v1 路由组
	apiV1 := r.Group("/api/v1")
	{
		// 3.1 公开路由组：/api/v1/auth（不需要认证）
		public := apiV1.Group("")
		{
			authHandler := handler.NewAuthHandler(deps.AuthService)
			authHandler.RegisterPublicRoutes(public)
		}

		// 3.2 认证路由组：/api/v1/*（需要 JWT 认证 + 租户隔离 + RBAC 权限）
		authorized := apiV1.Group("")
		authorized.Use(middleware.AuthMiddleware())
		authorized.Use(middleware.TenantMiddleware())
		authorized.Use(middleware.RBACMiddleware(""))
		{
			authHandler := handler.NewAuthHandler(deps.AuthService)
			authHandler.RegisterProtectedRoutes(authorized)

			// 示例：当前用户信息（用于测试认证）
			authorized.GET("/profile", func(c *gin.Context) {
				middleware.Success(c, gin.H{
					"user_id":   middleware.GetUserID(c),
					"tenant_id": middleware.GetTenantID(c),
					"username":  middleware.GetUsername(c),
					"roles":     middleware.GetRoles(c),
				})
			})
		}
	}
}
