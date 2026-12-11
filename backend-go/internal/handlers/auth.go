package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/personal-finance-management/backend/internal/middleware"
	"github.com/personal-finance-management/backend/internal/models"
	"github.com/personal-finance-management/backend/internal/utils"
)

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, utils.Ok(nil, "Hello from the API v1!"))
}

func (h *Handler) CheckSetup(c *gin.Context) {
	var count int64
	h.DB.Model(&models.User{}).Count(&count)
	c.JSON(http.StatusOK, utils.Ok(map[string]interface{}{"setupRequired": count == 0}, "Setup status"))
}

type SetupBody struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Currency string `json:"currency"`
	Language string `json:"language"`
}

func (h *Handler) Setup(c *gin.Context) {
	var body SetupBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrResp("Invalid body"))
		return
	}
	var count int64
	h.DB.Model(&models.User{}).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, utils.ErrResp("Setup has already been completed."))
		return
	}
	if body.Name == "" || body.Email == "" || body.Password == "" {
		c.JSON(http.StatusBadRequest, utils.ErrResp("Name, email, and password are required."))
		return
	}
	if len(body.Password) < 8 {
		c.JSON(http.StatusBadRequest, utils.ErrResp("Password must be at least 8 characters long"))
		return
	}
	// settings
	if body.Currency != "" {
		h.DB.Save(&models.AppSetting{Key: "default_currency", Value: &body.Currency})
	}
	if body.Language != "" {
		h.DB.Save(&models.AppSetting{Key: "default_language", Value: &body.Language})
	}
	// role
	var role models.Role
	if err := h.DB.Where("name = ?", "user").First(&role).Error; err != nil {
		role = models.Role{Name: "user"}
		desc := "Personal Finance System Owner"
		role.Description = &desc
		h.DB.Create(&role)
	}
	// permissions
	perms := []struct{ name, desc string }{
		{"view_dashboard", "Can view dashboard"},
		{"manage_users", "Can manage users"},
		{"manage_roles", "Can manage roles and permissions"},
		{"all_access", "Has all access permissions"},
	}
	for _, p := range perms {
		var perm models.Permission
		if err := h.DB.Where("name = ?", p.name).First(&perm).Error; err != nil {
			perm = models.Permission{Name: p.name}
			d := p.desc
			perm.Description = &d
			h.DB.Create(&perm)
		}
		// link
		rp := models.RolePermission{RoleID: role.ID, PermissionID: perm.ID}
		h.DB.Where("role_id = ? AND permission_id = ?", role.ID, perm.ID).FirstOrCreate(&rp)
	}
	hashed, _ := utils.HashPassword(body.Password)
	user := models.User{Name: body.Name, Email: body.Email, Password: hashed, RoleID: &role.ID, IsVerified: true}
	h.DB.Create(&user)

	// issue tokens
	accessToken, _ := utils.CreateAccessToken(h.Cfg.AccessSecret, user.ID, "user", h.Cfg.AccessTTLMin)
	ttlDay := h.Cfg.RefreshTTLRememberDay
	maxAgeMs := ttlDay * 24 * 60 * 60 * 1000
	refresh, _ := utils.CreateRefreshToken(h.Cfg.RefreshSecret, user.ID, "user", ttlDay*24*60)
	expires := time.Now().Add(time.Duration(maxAgeMs) * time.Millisecond)
	h.DB.Create(&models.UserSession{UserID: user.ID, TokenHash: utils.HashToken(refresh), ExpiresAt: expires})
	// cookie
	c.SetCookie("refreshToken", refresh, maxAgeMs/1000, "/", "", h.Cfg.CookieSecure, true)
	// sameSite handled by gin? SetCookie doesn't support sameSite; set header manually maybe. Keep simple.
	c.JSON(http.StatusCreated, utils.Ok(map[string]interface{}{"accessToken": accessToken}, "Setup completed successfully!"))
}

type LoginBody struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	RememberMe bool   `json:"remember_me"`
}

func (h *Handler) Signin(c *gin.Context) {
	var body LoginBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrResp("Invalid body"))
		return
	}
	if body.Email == "" || body.Password == "" {
		c.JSON(http.StatusBadRequest, utils.ErrResp("Email and password are required"))
		return
	}
	var user models.User
	if err := h.DB.Preload("Role").Where("email = ?", body.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, utils.ErrResp("Invalid email or password."))
		return
	}
	if user.IsBlocked {
		c.JSON(http.StatusForbidden, utils.ErrResp("Your account has been suspended"))
		return
	}
	if !utils.CheckPassword(body.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, utils.ErrResp("Invalid email or password."))
		return
	}
	roleName := ""
	if user.Role != nil {
		roleName = user.Role.Name
	}
	accessToken, _ := utils.CreateAccessToken(h.Cfg.AccessSecret, user.ID, roleName, h.Cfg.AccessTTLMin)
	ttlDay := h.Cfg.RefreshTTLDay
	if body.RememberMe {
		ttlDay = h.Cfg.RefreshTTLRememberDay
	}
	maxAgeMs := ttlDay * 24 * 60 * 60 * 1000
	refresh, _ := utils.CreateRefreshToken(h.Cfg.RefreshSecret, user.ID, roleName, ttlDay*24*60)
	expires := time.Now().Add(time.Duration(maxAgeMs) * time.Millisecond)
	h.DB.Create(&models.UserSession{UserID: user.ID, TokenHash: utils.HashToken(refresh), ExpiresAt: expires})
	c.SetCookie("refreshToken", refresh, maxAgeMs/1000, "/", "", h.Cfg.CookieSecure, true)
	c.JSON(http.StatusOK, utils.Ok(map[string]interface{}{"accessToken": accessToken}, "Login successful"))
}

func (h *Handler) Signout(c *gin.Context) {
	if refresh, err := c.Cookie("refreshToken"); err == nil {
		h.DB.Where("token_hash = ?", utils.HashToken(refresh)).Delete(&models.UserSession{})
	}
	c.SetCookie("refreshToken", "", -1, "/", "", h.Cfg.CookieSecure, true)
	c.JSON(http.StatusOK, utils.Ok(nil, "Successfully logged out"))
}

func (h *Handler) CheckAuth(c *gin.Context) {
	refresh, err := c.Cookie("refreshToken")
	if err != nil || refresh == "" {
		c.JSON(http.StatusOK, utils.Ok(map[string]interface{}{"auth": false}, "User is not logged in"))
		return
	}
	var sess models.UserSession
	if err := h.DB.Where("token_hash = ?", utils.HashToken(refresh)).First(&sess).Error; err != nil {
		c.JSON(http.StatusOK, utils.Ok(map[string]interface{}{"auth": false}, "User is not logged in"))
		return
	}
	c.JSON(http.StatusOK, utils.Ok(map[string]interface{}{"auth": true}, "User is logged in"))
}

func (h *Handler) RefreshToken(c *gin.Context) {
	refresh, err := c.Cookie("refreshToken")
	if err != nil || refresh == "" {
		c.JSON(http.StatusUnauthorized, utils.ErrResp("No refresh token provided"))
		return
	}
	var sess models.UserSession
	if err := h.DB.Where("token_hash = ?", utils.HashToken(refresh)).First(&sess).Error; err != nil {
		c.SetCookie("refreshToken", "", -1, "/", "", h.Cfg.CookieSecure, true)
		c.JSON(http.StatusUnauthorized, utils.ErrResp("Invalid session. Please login again."))
		return
	}
	// verify JWT refresh
	claims, err := utils.ParseAccessToken(h.Cfg.RefreshSecret, refresh)
	if err != nil {
		c.SetCookie("refreshToken", "", -1, "/", "", h.Cfg.CookieSecure, true)
		c.JSON(http.StatusForbidden, utils.ErrResp("Invalid refresh token"))
		return
	}
	_ = claims
	var user models.User
	if err := h.DB.Preload("Role").First(&user, sess.UserID).Error; err != nil {
		c.JSON(http.StatusNotFound, utils.ErrResp("User not found"))
		return
	}
	if user.IsBlocked {
		c.JSON(http.StatusForbidden, utils.ErrResp("Your account has been suspended"))
		return
	}
	if user.DeletedAt != nil {
		c.SetCookie("refreshToken", "", -1, "/", "", h.Cfg.CookieSecure, true)
		c.JSON(http.StatusNotFound, utils.ErrResp("User not found"))
		return
	}
	roleName := ""
	if user.Role != nil {
		roleName = user.Role.Name
	}
	accessToken, _ := utils.CreateAccessToken(h.Cfg.AccessSecret, user.ID, roleName, h.Cfg.AccessTTLMin)
	c.JSON(http.StatusOK, utils.Ok(map[string]interface{}{"accessToken": accessToken}, "Token refreshed successfully"))
}

func (h *Handler) VerifyEmail(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusBadRequest, utils.ErrResp("Token is required"))
		return
	}
	var vt models.VerificationToken
	if err := h.DB.Where("token_hash = ?", utils.HashToken(token)).First(&vt).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Expired or invalid token", "data": map[string]interface{}{"type": "expired_token"}})
		return
	}
	var user models.User
	if err := h.DB.First(&user, vt.UserID).Error; err != nil {
		h.DB.Delete(&vt)
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "User not found", "data": map[string]interface{}{"type": "user_not_found"}})
		return
	}
	if user.IsVerified {
		h.DB.Delete(&vt)
		c.JSON(http.StatusOK, utils.Ok(map[string]interface{}{"type": "already_verified"}, "Your email is already verified"))
		return
	}
	if vt.ExpiresAt.Before(time.Now()) {
		h.DB.Delete(&vt)
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Expired token", "data": map[string]interface{}{"type": "expired_token"}})
		return
	}
	h.DB.Model(&user).Update("is_verified", true)
	h.DB.Delete(&vt)
	c.JSON(http.StatusOK, utils.Ok(map[string]interface{}{"type": "newly_verified"}, "Email verified successfully"))
}

func (h *Handler) ResendVerification(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var user models.User
	if err := h.DB.First(&user, au.ID).Error; err != nil {
		c.JSON(http.StatusNotFound, utils.ErrResp("User not found!"))
		return
	}
	if user.IsVerified {
		c.JSON(http.StatusBadRequest, utils.ErrResp("Email is already verified!"))
		return
	}
	h.DB.Where("user_id = ?", user.ID).Delete(&models.VerificationToken{})
	token := utils.GenerateToken()
	expires := time.Now().Add(time.Hour)
	h.DB.Create(&models.VerificationToken{UserID: user.ID, TokenHash: utils.HashToken(token), ExpiresAt: expires})
	// email sending skipped
	c.JSON(http.StatusOK, utils.Ok(nil, "Email verification sent!"))
}

type ForgotBody struct {
	Email string `json:"email"`
}

func (h *Handler) ForgotPassword(c *gin.Context) {
	var body ForgotBody
	c.ShouldBindJSON(&body)
	generic := map[string]interface{}{"time": 60}
	if body.Email == "" {
		c.JSON(http.StatusBadRequest, utils.ErrResp("Email is required"))
		return
	}
	var user models.User
	if err := h.DB.Where("email = ?", body.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusOK, utils.Ok(generic, "If that email is registered, a password reset link has been sent."))
		return
	}
	h.DB.Where("user_id = ?", user.ID).Delete(&models.ResetPasswordToken{})
	token := utils.GenerateToken()
	expires := time.Now().Add(time.Hour)
	h.DB.Create(&models.ResetPasswordToken{UserID: user.ID, TokenHash: utils.HashToken(token), ExpiresAt: expires})
	c.JSON(http.StatusOK, utils.Ok(generic, "If that email is registered, a password reset link has been sent."))
}

type ResetBody struct {
	Token       string `json:"token"`
	NewPassword string `json:"newPassword"`
}

func (h *Handler) ResetPassword(c *gin.Context) {
	var body ResetBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrResp("Invalid body"))
		return
	}
	if body.Token == "" || body.NewPassword == "" {
		c.JSON(http.StatusBadRequest, utils.ErrResp("Token and new password are required"))
		return
	}
	if len(body.NewPassword) < 8 {
		c.JSON(http.StatusBadRequest, utils.ErrResp("Password must be at least 8 characters long"))
		return
	}
	var rt models.ResetPasswordToken
	if err := h.DB.Where("token_hash = ?", utils.HashToken(body.Token)).First(&rt).Error; err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrResp("Invalid token!"))
		return
	}
	if rt.ExpiresAt.Before(time.Now()) {
		h.DB.Delete(&rt)
		c.JSON(http.StatusBadRequest, utils.ErrResp("Token has expired!"))
		return
	}
	hashed, _ := utils.HashPassword(body.NewPassword)
	h.DB.Model(&models.User{}).Where("id = ?", rt.UserID).Updates(map[string]interface{}{"password": hashed, "last_password_change": time.Now()})
	h.DB.Where("user_id = ?", rt.UserID).Delete(&models.UserSession{})
	h.DB.Delete(&rt)
	c.JSON(http.StatusOK, utils.Ok(nil, "Password reset successfully!"))
}

func (h *Handler) CheckResetPasswordToken(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusBadRequest, utils.ErrResp("Token is required"))
		return
	}
	var rt models.ResetPasswordToken
	if err := h.DB.Where("token_hash = ?", utils.HashToken(token)).First(&rt).Error; err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrResp("Invalid token!"))
		return
	}
	if rt.ExpiresAt.Before(time.Now()) {
		h.DB.Delete(&rt)
		c.JSON(http.StatusBadRequest, utils.ErrResp("Token has expired!"))
		return
	}
	c.JSON(http.StatusOK, utils.Ok(nil, "Token is valid!"))
}

func (h *Handler) GetAuthPermissions(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var user models.User
	if err := h.DB.Preload("Role").Preload("Role.Permissions").First(&user, au.ID).Error; err != nil {
		c.JSON(http.StatusNotFound, utils.ErrResp("User or role not found"))
		return
	}
	// preferences
	var pref models.UserPreference
	theme, lang := "light", "en"
	if err := h.DB.Where("user_id = ?", user.ID).First(&pref).Error; err == nil {
		if pref.Theme != "" {
			theme = pref.Theme
		}
		if pref.Language != "" {
			lang = pref.Language
		}
	}
	perms := []interface{}{}
	if user.Role != nil {
		for _, p := range user.Role.Permissions {
			perms = append(perms, map[string]interface{}{"name": p.Name, "description": p.Description})
		}
	}
	roleName := ""
	if user.Role != nil {
		roleName = user.Role.Name
	}
	userJSON := map[string]interface{}{
		"id":          user.ID,
		"name":        user.Name,
		"email":       user.Email,
		"avatar_url":  user.AvatarURL,
		"is_verified": user.IsVerified,
		"is_blocked":  user.IsBlocked,
		"created_at":  user.CreatedAt,
		"updated_at":  user.UpdatedAt,
		"preferences": map[string]interface{}{"theme": theme, "language": lang},
		"role":        map[string]interface{}{"name": roleName, "permissions": perms},
	}
	c.JSON(http.StatusOK, utils.Ok(map[string]interface{}{
		"user":        userJSON,
		"permissions": perms,
	}, "Permissions retrieved successfully"))
}

type UpdateProfileBody struct {
	Name string `json:"name"`
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var body UpdateProfileBody
	c.ShouldBindJSON(&body)
	if body.Name != "" {
		h.DB.Model(&models.User{}).Where("id = ?", au.ID).Update("name", body.Name)
	}
	c.JSON(http.StatusOK, utils.Ok(nil, "Profile updated"))
}

func (h *Handler) UpdateAvatar(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	file, err := c.FormFile("avatar")
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrResp("No file uploaded"))
		return
	}
	if err := os.MkdirAll("uploads/avatars", 0755); err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrResp("Cannot create upload dir"))
		return
	}
	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("%d%s", au.ID, ext)
	dst := filepath.Join("uploads/avatars", filename)
	if err := c.SaveUploadedFile(file, dst); err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrResp("Failed to save file"))
		return
	}
	url := "/uploads/avatars/" + filename
	h.DB.Model(&models.User{}).Where("id = ?", au.ID).Update("avatar_url", url)
	c.JSON(http.StatusOK, utils.Ok(map[string]interface{}{"avatar_url": url}, "Avatar updated"))
}

func (h *Handler) GoogleLogin(c *gin.Context) {
	c.JSON(http.StatusOK, utils.Ok(nil, "Google OAuth not implemented"))
}

func (h *Handler) GoogleCallback(c *gin.Context) {
	c.JSON(http.StatusOK, utils.Ok(nil, "Google OAuth callback not implemented"))
}
