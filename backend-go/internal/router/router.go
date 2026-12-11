package router

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/personal-finance-management/backend/internal/config"
	"github.com/personal-finance-management/backend/internal/handlers"
	"github.com/personal-finance-management/backend/internal/middleware"
	"gorm.io/gorm"
)

func Setup(db *gorm.DB, cfg *config.Config) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	if cfg.NodeEnv != "production" {
		gin.SetMode(gin.DebugMode)
	}
	r := gin.New()
	r.RedirectTrailingSlash = false
	r.Use(gin.Recovery())
	r.Use(middleware.SetDB(db))
	r.Use(middleware.SetCfg(cfg))

	h := handlers.New(db, cfg)

	// serve uploaded avatars
	r.Static("/uploads", "./uploads")

	// CORS simple
	r.Use(func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		allowed := false
		for _, o := range cfg.CORSOrigins {
			if o == origin || o == "*" {
				allowed = true
				break
			}
		}
		if allowed {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
		}
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization,Content-Type")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	api := r.Group("/api")
	{
		api.GET("/", h.Health)
		api.GET("/health", h.Health)

		// auth
		api.GET("/check-setup", h.CheckSetup)
		api.POST("/setup", middleware.RateLimit(5, time.Minute*15), h.Setup)
		api.POST("/signin", middleware.RateLimit(10, time.Minute*15), h.Signin)
		api.GET("/checkauth", h.CheckAuth)
		api.GET("/token", h.RefreshToken)
		api.DELETE("/signout", middleware.AuthRequired(cfg), h.Signout)
		api.GET("/verify-email", h.VerifyEmail)
		api.GET("/resend-verification-email", middleware.AuthRequired(cfg), h.ResendVerification)
		api.POST("/forgot-password", middleware.RateLimit(5, time.Minute*15), h.ForgotPassword)
		api.POST("/reset-password", middleware.RateLimit(5, time.Minute*15), h.ResetPassword)
		api.GET("/check-reset-password-token", h.CheckResetPasswordToken)
		api.GET("/get-auth-permissions", middleware.AuthRequired(cfg), h.GetAuthPermissions)
		api.PUT("/profile", middleware.AuthRequired(cfg), h.UpdateProfile)
		api.PUT("/profile/avatar", middleware.AuthRequired(cfg), h.UpdateAvatar)
		api.GET("/auth/google", h.GoogleLogin)
		api.GET("/auth/google/callback", h.GoogleCallback)

		// users
		api.GET("/all-users", middleware.AuthRequired(cfg), middleware.RequirePermission(cfg, "manage_users"), h.AllUsers)
		ug := api.Group("/users")
		ug.Use(middleware.AuthRequired(cfg), middleware.RequirePermission(cfg, "manage_users"))
		{
			ug.POST("", h.CreateUser)
			ug.GET("", h.ListUsers)
			ug.POST("/bulk", h.BulkCreateUsers)
			ug.DELETE("/bulk-delete", h.BulkDeleteUsers)
			ug.GET("/:id", h.GetUser)
			ug.PUT("/:id", h.UpdateUser)
			ug.PUT("/:id/reset-password", h.ResetUserPassword)
			ug.DELETE("/:id", h.DeleteUser)
		}

		// roles
		api.GET("/roles", middleware.AuthRequired(cfg), h.ListRoles)
		rg := api.Group("/roles")
		rg.Use(middleware.AuthRequired(cfg), middleware.RequirePermission(cfg, "manage_roles"))
		{
			rg.POST("/bulk", h.BulkCreateRoles)
			rg.DELETE("/bulk-delete", h.BulkDeleteRoles)
			rg.GET("/:id", h.GetRole)
			rg.POST("", h.CreateRole)
			rg.PUT("/:id", h.UpdateRole)
			rg.DELETE("/:id", h.DeleteRole)
			rg.GET("/:id/permissions", h.GetRolePermissions)
			rg.POST("/:id/permissions", h.AssignRolePermissions)
			rg.DELETE("/:id/permissions", h.RemoveRolePermissions)
		}

		// permissions
		pg := api.Group("/permissions")
		pg.Use(middleware.AuthRequired(cfg), middleware.RequirePermission(cfg, "manage_roles"))
		{
			pg.GET("", h.ListPermissions)
			pg.POST("/bulk", h.BulkCreatePermissions)
			pg.DELETE("/bulk-delete", h.BulkDeletePermissions)
			pg.GET("/:id", h.GetPermission)
			pg.POST("", h.CreatePermission)
			pg.PUT("/:id", h.UpdatePermission)
			pg.DELETE("/:id", h.DeletePermission)
		}

		// activities
		api.GET("/activities", middleware.AuthRequired(cfg), h.MyActivities)
		api.DELETE("/activities/:id", middleware.AuthRequired(cfg), middleware.RequirePermission(cfg, "manage_users"), h.DeleteActivity)
		api.GET("/users/:id/activities", middleware.AuthRequired(cfg), middleware.RequirePermission(cfg, "manage_users"), h.UserActivities)

		// analytics
		api.GET("/dashboard", middleware.AuthRequired(cfg), middleware.RequirePermission(cfg, "view_dashboard"), h.DashboardAnalytics)
		api.GET("/analytics/dashboard", middleware.AuthRequired(cfg), middleware.RequirePermission(cfg, "view_dashboard"), h.DashboardAnalytics)
		api.GET("/analytics/export-database", middleware.AuthRequired(cfg), middleware.RequirePermission(cfg, "manage_users"), h.ExportDatabase)

		// settings
		api.GET("/settings", middleware.AuthRequired(cfg), h.GetSettings)
		api.PUT("/settings", middleware.AuthRequired(cfg), middleware.RequirePermission(cfg, "manage_users"), h.UpdateSettings)

		// preferences
		api.GET("/preferences", middleware.AuthRequired(cfg), h.GetPreferences)
		api.PUT("/preferences", middleware.AuthRequired(cfg), h.UpdatePreferences)

		// finance
		fg := api.Group("")
		fg.Use(middleware.AuthRequired(cfg))
		{
			// categories
			fg.GET("/categories", h.CatList)
			fg.POST("/categories", h.CatCreate)
			fg.POST("/categories/bulk", h.CatBulk)
			fg.DELETE("/categories/bulk-delete", h.CatBulkDelete)
			fg.GET("/categories/:id", h.CatGet)
			fg.PUT("/categories/:id", h.CatUpdate)
			fg.DELETE("/categories/:id", h.CatDelete)

			// transactions
			fg.GET("/transactions", h.TxnList)
			fg.GET("/transactions/export", h.TxnExport)
			fg.POST("/transactions", h.TxnCreate)
			fg.POST("/transactions/bulk", h.TxnBulk)
			fg.DELETE("/transactions/bulk-delete", h.TxnBulkDelete)
			fg.GET("/transactions/:id", h.TxnGet)
			fg.PUT("/transactions/:id", h.TxnUpdate)
			fg.DELETE("/transactions/:id", h.TxnDelete)

			// budgets
			fg.GET("/budgets", h.BudgetList)
			fg.POST("/budgets", h.BudgetCreate)
			fg.POST("/budgets/bulk", h.BudgetBulk)
			fg.DELETE("/budgets/bulk-delete", h.BudgetBulkDelete)
			fg.GET("/budgets/:id", h.BudgetGet)
			fg.PUT("/budgets/:id", h.BudgetUpdate)
			fg.DELETE("/budgets/:id", h.BudgetDelete)

			// goals
			fg.GET("/goals", h.GoalList)
			fg.POST("/goals", h.GoalCreate)
			fg.POST("/goals/bulk", h.GoalBulk)
			fg.DELETE("/goals/bulk-delete", h.GoalBulkDelete)
			fg.GET("/goals/:id", h.GoalGet)
			fg.PUT("/goals/:id", h.GoalUpdate)
			fg.DELETE("/goals/:id", h.GoalDelete)

			// recurring
			fg.GET("/recurring-transactions", h.RecList)
			fg.POST("/recurring-transactions", h.RecCreate)
			fg.POST("/recurring-transactions/generate", h.RecGenerate)
			fg.POST("/recurring-transactions/bulk", h.RecBulk)
			fg.DELETE("/recurring-transactions/bulk-delete", h.RecBulkDelete)
			fg.GET("/recurring-transactions/:id", h.RecGet)
			fg.PUT("/recurring-transactions/:id", h.RecUpdate)
			fg.DELETE("/recurring-transactions/:id", h.RecDelete)
		}
	}

	return r
}
