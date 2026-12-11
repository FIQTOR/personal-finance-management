package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/personal-finance-management/backend/internal/middleware"
	"github.com/personal-finance-management/backend/internal/models"
	"github.com/personal-finance-management/backend/internal/utils"
)

func (h *Handler) ListRoles(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	if !middleware.HasPermission(h.DB, au.ID, "view_dashboard") && !middleware.HasPermission(h.DB, au.ID, "manage_users") {
		c.JSON(http.StatusForbidden, utils.ErrResp("Insufficient permissions"))
		return
	}
	var roles []models.Role
	h.DB.Preload("Permissions").Find(&roles)
	c.JSON(http.StatusOK, utils.Ok(map[string]interface{}{"roles": roles, "total": len(roles)}, "Roles retrieved"))
}

func (h *Handler) CreateRole(c *gin.Context) {
	var body struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	c.ShouldBindJSON(&body)
	desc := body.Description
	role := models.Role{Name: body.Name, Description: &desc}
	h.DB.Create(&role)
	c.JSON(http.StatusCreated, utils.Ok(role, "Role created"))
}

func (h *Handler) BulkCreateRoles(c *gin.Context) {
	var payload struct {
		Items []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"items"`
	}
	c.ShouldBindJSON(&payload)
	bodies := payload.Items
	var roles []models.Role
	for _, b := range bodies {
		desc := b.Description
		roles = append(roles, models.Role{Name: b.Name, Description: &desc})
	}
	h.DB.Create(&roles)
	c.JSON(http.StatusCreated, utils.Ok(roles, "Roles created"))
}

func (h *Handler) BulkDeleteRoles(c *gin.Context) {
	var payload struct {
		IDs []uint64 `json:"ids"`
	}
	c.ShouldBindJSON(&payload)
	h.DB.Delete(&models.Role{}, payload.IDs)
	c.JSON(http.StatusOK, utils.Ok(nil, "Roles deleted"))
}

func (h *Handler) GetRole(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var role models.Role
	if err := h.DB.Preload("Permissions").First(&role, id).Error; err != nil {
		c.JSON(http.StatusNotFound, utils.ErrResp("Role not found"))
		return
	}
	c.JSON(http.StatusOK, utils.Ok(role, "Role retrieved"))
}

func (h *Handler) UpdateRole(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var body map[string]interface{}
	c.ShouldBindJSON(&body)
	h.DB.Model(&models.Role{}).Where("id = ?", id).Updates(body)
	var role models.Role
	h.DB.First(&role, id)
	c.JSON(http.StatusOK, utils.Ok(role, "Role updated"))
}

func (h *Handler) DeleteRole(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	h.DB.Delete(&models.Role{}, id)
	c.JSON(http.StatusOK, utils.Ok(nil, "Role deleted"))
}

func (h *Handler) GetRolePermissions(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64) // roleId
	var perms []models.Permission
	h.DB.Table("permissions").
		Joins("JOIN role_permissions rp ON rp.permission_id = permissions.id").
		Where("rp.role_id = ?", id).Find(&perms)
	c.JSON(http.StatusOK, utils.Ok(perms, "Permissions retrieved"))
}

func (h *Handler) AssignRolePermissions(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64) // roleId
	var body struct {
		PermissionIDs []uint64 `json:"permission_ids"`
	}
	c.ShouldBindJSON(&body)
	for _, pid := range body.PermissionIDs {
		rp := models.RolePermission{RoleID: id, PermissionID: pid}
		h.DB.Where("role_id = ? AND permission_id = ?", id, pid).FirstOrCreate(&rp)
	}
	c.JSON(http.StatusOK, utils.Ok(nil, "Permissions assigned"))
}

func (h *Handler) RemoveRolePermissions(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var body struct {
		PermissionIDs []uint64 `json:"permission_ids"`
	}
	c.ShouldBindJSON(&body)
	h.DB.Where("role_id = ? AND permission_id IN ?", id, body.PermissionIDs).Delete(&models.RolePermission{})
	c.JSON(http.StatusOK, utils.Ok(nil, "Permissions removed"))
}
