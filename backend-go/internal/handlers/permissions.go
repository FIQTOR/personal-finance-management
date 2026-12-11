package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/personal-finance-management/backend/internal/models"
	"github.com/personal-finance-management/backend/internal/utils"
)

func (h *Handler) ListPermissions(c *gin.Context) {
	var perms []models.Permission
	h.DB.Find(&perms)
	c.JSON(http.StatusOK, utils.Ok(map[string]interface{}{"permissions": perms, "total": len(perms)}, "Permissions retrieved"))
}

func (h *Handler) CreatePermission(c *gin.Context) {
	var body struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	c.ShouldBindJSON(&body)
	desc := body.Description
	perm := models.Permission{Name: body.Name, Description: &desc}
	h.DB.Create(&perm)
	c.JSON(http.StatusCreated, utils.Ok(perm, "Permission created"))
}

func (h *Handler) BulkCreatePermissions(c *gin.Context) {
	var payload struct {
		Items []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"items"`
	}
	c.ShouldBindJSON(&payload)
	bodies := payload.Items
	var perms []models.Permission
	for _, b := range bodies {
		desc := b.Description
		perms = append(perms, models.Permission{Name: b.Name, Description: &desc})
	}
	h.DB.Create(&perms)
	c.JSON(http.StatusCreated, utils.Ok(perms, "Permissions created"))
}

func (h *Handler) BulkDeletePermissions(c *gin.Context) {
	var payload struct {
		IDs []uint64 `json:"ids"`
	}
	c.ShouldBindJSON(&payload)
	h.DB.Delete(&models.Permission{}, payload.IDs)
	c.JSON(http.StatusOK, utils.Ok(nil, "Permissions deleted"))
}

func (h *Handler) GetPermission(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var perm models.Permission
	if err := h.DB.First(&perm, id).Error; err != nil {
		c.JSON(http.StatusNotFound, utils.ErrResp("Permission not found"))
		return
	}
	c.JSON(http.StatusOK, utils.Ok(perm, "Permission retrieved"))
}

func (h *Handler) UpdatePermission(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var body map[string]interface{}
	c.ShouldBindJSON(&body)
	h.DB.Model(&models.Permission{}).Where("id = ?", id).Updates(body)
	var perm models.Permission
	h.DB.First(&perm, id)
	c.JSON(http.StatusOK, utils.Ok(perm, "Permission updated"))
}

func (h *Handler) DeletePermission(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	h.DB.Delete(&models.Permission{}, id)
	c.JSON(http.StatusOK, utils.Ok(nil, "Permission deleted"))
}
