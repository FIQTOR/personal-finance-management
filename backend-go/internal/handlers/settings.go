package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/personal-finance-management/backend/internal/models"
	"github.com/personal-finance-management/backend/internal/utils"
)

func (h *Handler) GetSettings(c *gin.Context) {
	var settings []models.AppSetting
	h.DB.Find(&settings)
	m := map[string]interface{}{}
	for _, s := range settings {
		m[s.Key] = s.Value
	}
	c.JSON(http.StatusOK, utils.Ok(m, "Settings retrieved"))
}

func (h *Handler) UpdateSettings(c *gin.Context) {
	var body map[string]interface{}
	c.ShouldBindJSON(&body)
	allowed := map[string]bool{"default_currency": true, "default_language": true}
	for k, v := range body {
		if !allowed[k] {
			continue
		}
		val := ""
		if v != nil {
			val = toString(v)
		}
		vv := val
		h.DB.Save(&models.AppSetting{Key: k, Value: &vv})
	}
	c.JSON(http.StatusOK, utils.Ok(nil, "Settings updated"))
}

func toString(v interface{}) string {
	switch t := v.(type) {
	case string:
		return t
	default:
		return ""
	}
}
