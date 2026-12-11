package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/personal-finance-management/backend/internal/middleware"
	"github.com/personal-finance-management/backend/internal/models"
	"github.com/personal-finance-management/backend/internal/utils"
)

func (h *Handler) MyActivities(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var acts []models.UserActivity
	h.DB.Where("user_id = ?", au.ID).Order("id desc").Find(&acts)
	c.JSON(http.StatusOK, utils.Ok(gin.H{
		"activities": acts,
		"pagination": gin.H{
			"total": len(acts),
			"page":  1,
			"pages": 1,
		},
	}, "Activities retrieved"))
}

func (h *Handler) UserActivities(c *gin.Context) {
	uid, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var acts []models.UserActivity
	h.DB.Where("user_id = ?", uid).Order("id desc").Find(&acts)
	c.JSON(http.StatusOK, utils.Ok(gin.H{
		"activities": acts,
		"pagination": gin.H{
			"total": len(acts),
			"page":  1,
			"pages": 1,
		},
	}, "Activities retrieved"))
}

func (h *Handler) DeleteActivity(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	h.DB.Delete(&models.UserActivity{}, id)
	c.JSON(http.StatusOK, utils.Ok(nil, "Activity deleted"))
}
