package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/personal-finance-management/backend/internal/models"
	"github.com/personal-finance-management/backend/internal/utils"
)

func (h *Handler) DashboardAnalytics(c *gin.Context) {
	var users, categories, transactions, budgets, goals int64
	h.DB.Model(&models.User{}).Count(&users)
	h.DB.Model(&models.Category{}).Count(&categories)
	h.DB.Model(&models.Transaction{}).Count(&transactions)
	h.DB.Model(&models.Budget{}).Count(&budgets)
	h.DB.Model(&models.Goal{}).Count(&goals)
	c.JSON(http.StatusOK, utils.Ok(map[string]interface{}{
		"users":        users,
		"categories":   categories,
		"transactions": transactions,
		"budgets":      budgets,
		"goals":        goals,
	}, "Dashboard analytics"))
}

func (h *Handler) ExportDatabase(c *gin.Context) {
	c.JSON(http.StatusOK, utils.Ok(nil, "Export not implemented"))
}
