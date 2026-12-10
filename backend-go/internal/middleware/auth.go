package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/personal-finance-management/backend/internal/config"
	"github.com/personal-finance-management/backend/internal/models"
	"github.com/personal-finance-management/backend/internal/utils"
	"gorm.io/gorm"
)

type AuthUser struct {
	ID   uint64
	Role string
}

func GetDB(c *gin.Context) *gorm.DB {
	v, _ := c.Get("db")
	return v.(*gorm.DB)
}

func SetDB(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("db", db)
		c.Next()
	}
}

func SetCfg(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("cfg", cfg)
		c.Next()
	}
}

func GetCfg(c *gin.Context) *config.Config {
	v, _ := c.Get("cfg")
	return v.(*config.Config)
}

func AuthRequired(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := ""
		if h := c.GetHeader("Authorization"); h != "" {
			if strings.HasPrefix(h, "Bearer ") {
				token = strings.TrimPrefix(h, "Bearer ")
			}
		}
		if token == "" {
			if ck, err := c.Cookie("accessToken"); err == nil {
				token = ck
			}
		}
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, utils.ErrResp("No token provided"))
			return
		}
		claims, err := utils.ParseAccessToken(cfg.AccessSecret, token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, utils.ErrResp("Invalid or expired token"))
			return
		}
		// load user
		var user models.User
		db := GetDB(c)
		if err := db.First(&user, claims.ID).Error; err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, utils.ErrResp("User not found"))
			return
		}
		if user.IsBlocked {
			c.AbortWithStatusJSON(http.StatusForbidden, utils.ErrResp("Account suspended"))
			return
		}
		c.Set("authUser", AuthUser{ID: user.ID, Role: claims.Role})
		c.Next()
	}
}

func GetAuthUser(c *gin.Context) AuthUser {
	v, _ := c.Get("authUser")
	return v.(AuthUser)
}

func HasPermission(db *gorm.DB, userID uint64, perm string) bool {
	var roleID *uint64
	db.Model(&models.User{}).Select("role_id").Where("id = ?", userID).Scan(&roleID)
	if roleID == nil {
		return false
	}
	var count int64
	db.Table("permissions").
		Joins("JOIN role_permissions rp ON rp.permission_id = permissions.id").
		Where("rp.role_id = ? AND permissions.name = ?", *roleID, perm).
		Count(&count)
	return count > 0
}

func RequirePermission(cfg *config.Config, perm string) gin.HandlerFunc {
	return func(c *gin.Context) {
		au := GetAuthUser(c)
		db := GetDB(c)
		if !HasPermission(db, au.ID, perm) {
			c.AbortWithStatusJSON(403, utils.ErrResp("Insufficient permissions"))
			return
		}
		c.Next()
	}
}
