package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/personal-finance-management/backend/internal/middleware"
	"github.com/personal-finance-management/backend/internal/models"
	"github.com/personal-finance-management/backend/internal/utils"
)

func (h *Handler) GetPreferences(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var pref models.UserPreference
	if err := h.DB.Where("user_id = ?", au.ID).First(&pref).Error; err != nil {
		c.JSON(http.StatusOK, utils.Ok(map[string]interface{}{"theme": "light", "language": "en"}, "Preferences retrieved"))
		return
	}
	theme := pref.Theme
	if theme == "" {
		theme = "light"
	}
	lang := pref.Language
	if lang == "" {
		lang = "en"
	}
	c.JSON(http.StatusOK, utils.Ok(map[string]interface{}{"theme": theme, "language": lang}, "Preferences retrieved"))
}

func (h *Handler) UpdatePreferences(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var body struct {
		Theme    string `json:"theme"`
		Language string `json:"language"`
	}
	c.ShouldBindJSON(&body)
	var pref models.UserPreference
	if err := h.DB.Where("user_id = ?", au.ID).First(&pref).Error; err != nil {
		pref = models.UserPreference{UserID: au.ID, Theme: body.Theme, Language: body.Language}
		h.DB.Create(&pref)
	} else {
		h.DB.Model(&pref).Updates(map[string]interface{}{"theme": body.Theme, "language": body.Language})
	}
	c.JSON(http.StatusOK, utils.Ok(nil, "Preferences updated"))
}
