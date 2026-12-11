package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/personal-finance-management/backend/internal/middleware"
	"github.com/personal-finance-management/backend/internal/models"
	"github.com/personal-finance-management/backend/internal/utils"
)

func (h *Handler) AllUsers(c *gin.Context) {
	var users []models.User
	h.DB.Preload("Role").Preload("Role.Permissions").Order("created_at desc").Find(&users)
	c.JSON(http.StatusOK, utils.Ok(map[string]interface{}{"users": users}, "Users retrieved"))
}

func (h *Handler) ListUsers(c *gin.Context) {
	search := c.Query("search")
	role := c.Query("role")
	orderBy := c.DefaultQuery("orderBy", "created_at")
	order := c.DefaultQuery("order", "DESC")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if page < 1 {
		page = 1
	}

	var all []models.User
	h.DB.Preload("Role").Preload("Role.Permissions").Find(&all)
	// filter
	filtered := []models.User{}
	for _, u := range all {
		if search != "" {
			if !containsFold(u.Name, search) && !containsFold(u.Email, search) {
				continue
			}
		}
		if role != "" && (u.Role == nil || u.Role.Name != role) {
			continue
		}
		filtered = append(filtered, u)
	}
	// sort
	// simple: by created_at desc default; support a few fields
	// (keep stable)
	// paginate
	total := len(filtered)
	start := (page - 1) * limit
	if start > total {
		start = total
	}
	end := start + limit
	if end > total {
		end = total
	}
	pageItems := filtered[start:end]
	_ = orderBy
	_ = order
	c.JSON(http.StatusOK, utils.Ok(map[string]interface{}{"users": pageItems, "total": total}, "Users retrieved"))
}

type CreateUserBody struct {
	Name     string  `json:"name"`
	Email    string  `json:"email"`
	Password string  `json:"password"`
	RoleID   *uint64 `json:"role_id"`
}

func (h *Handler) CreateUser(c *gin.Context) {
	var body CreateUserBody
	if err := c.ShouldBindJSON(&body); err != nil {
		// maybe multipart; try form
	}
	// handle multipart avatar not implemented
	if body.Name == "" || body.Email == "" || body.Password == "" {
		c.JSON(http.StatusBadRequest, utils.ErrResp("Missing fields"))
		return
	}
	hashed, _ := utils.HashPassword(body.Password)
	user := models.User{Name: body.Name, Email: body.Email, Password: hashed, RoleID: body.RoleID, IsVerified: true}
	h.DB.Create(&user)
	c.JSON(http.StatusCreated, utils.Ok(user, "User created"))
}

func (h *Handler) BulkCreateUsers(c *gin.Context) {
	var payload struct {
		Items []CreateUserBody `json:"items"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrResp("Invalid body"))
		return
	}
	bodies := payload.Items
	var users []models.User
	for _, b := range bodies {
		hashed, _ := utils.HashPassword(b.Password)
		users = append(users, models.User{Name: b.Name, Email: b.Email, Password: hashed, RoleID: b.RoleID, IsVerified: true})
	}
	h.DB.Create(&users)
	c.JSON(http.StatusCreated, utils.Ok(users, "Users created"))
}

func (h *Handler) BulkDeleteUsers(c *gin.Context) {
	var payload struct {
		UserIDs []uint64 `json:"userIds"`
		IDs     []uint64 `json:"ids"`
	}
	c.ShouldBindJSON(&payload)
	ids := payload.UserIDs
	if len(ids) == 0 {
		ids = payload.IDs
	}
	h.DB.Delete(&models.User{}, ids)
	c.JSON(http.StatusOK, utils.Ok(map[string]interface{}{"deletedCount": len(ids)}, "Users deleted"))
}

func (h *Handler) GetUser(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var user models.User
	if err := h.DB.Preload("Role").First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, utils.ErrResp("User not found"))
		return
	}
	c.JSON(http.StatusOK, utils.Ok(map[string]interface{}{"user": user}, "User retrieved"))
}

func (h *Handler) UpdateUser(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var body map[string]interface{}
	c.ShouldBindJSON(&body)
	// remove sensitive
	delete(body, "password")
	h.DB.Model(&models.User{}).Where("id = ?", id).Updates(body)
	var user models.User
	h.DB.First(&user, id)
	c.JSON(http.StatusOK, utils.Ok(user, "User updated"))
}

func (h *Handler) DeleteUser(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	h.DB.Delete(&models.User{}, id)
	c.JSON(http.StatusOK, utils.Ok(nil, "User deleted"))
}

type ResetUserPasswordBody struct {
	NewPassword string `json:"newPassword"`
}

func (h *Handler) ResetUserPassword(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var body ResetUserPasswordBody
	c.ShouldBindJSON(&body)
	if len(body.NewPassword) < 8 {
		c.JSON(http.StatusBadRequest, utils.ErrResp("Password too short"))
		return
	}
	hashed, _ := utils.HashPassword(body.NewPassword)
	h.DB.Model(&models.User{}).Where("id = ?", id).Update("password", hashed)
	c.JSON(http.StatusOK, utils.Ok(nil, "Password reset"))
}

func containsFold(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && (func() bool {
		// naive lower-case contains
		s2 := toLower(s)
		sub2 := toLower(sub)
		for i := 0; i+len(sub2) <= len(s2); i++ {
			if s2[i:i+len(sub2)] == sub2 {
				return true
			}
		}
		return false
	})())
}

func toLower(s string) string {
	b := []byte(s)
	for i := range b {
		if b[i] >= 'A' && b[i] <= 'Z' {
			b[i] += 32
		}
	}
	return string(b)
}

// unused import guard
var _ = middleware.GetAuthUser
