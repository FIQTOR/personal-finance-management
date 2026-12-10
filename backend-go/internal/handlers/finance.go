package handlers

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/personal-finance-management/backend/internal/middleware"
	"github.com/personal-finance-management/backend/internal/models"
	"github.com/personal-finance-management/backend/internal/utils"
)

// Categories
func (h *Handler) CatList(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var list []models.Category
	h.DB.Where("user_id = ?", au.ID).Find(&list)
	c.JSON(http.StatusOK, utils.Ok(list, "Categories retrieved"))
}

func (h *Handler) CatCreate(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var body struct {
		Name  string `json:"name"`
		Type  string `json:"type"`
		Icon  string `json:"icon"`
		Color string `json:"color"`
	}
	c.ShouldBindJSON(&body)
	cat := models.Category{UserID: au.ID, Name: body.Name, Type: body.Type}
	if body.Icon != "" {
		i := body.Icon
		cat.Icon = &i
	}
	if body.Color != "" {
		col := body.Color
		cat.Color = &col
	}
	h.DB.Create(&cat)
	c.JSON(http.StatusCreated, utils.Ok(cat, "Category created"))
}

func (h *Handler) CatBulk(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var payload struct {
		Items []struct {
			Name  string `json:"name"`
			Type  string `json:"type"`
			Icon  string `json:"icon"`
			Color string `json:"color"`
		} `json:"items"`
	}
	c.ShouldBindJSON(&payload)
	bodies := payload.Items
	var list []models.Category
	for _, b := range bodies {
		cat := models.Category{UserID: au.ID, Name: b.Name, Type: b.Type}
		if b.Icon != "" {
			i := b.Icon
			cat.Icon = &i
		}
		if b.Color != "" {
			col := b.Color
			cat.Color = &col
		}
		list = append(list, cat)
	}
	h.DB.Create(&list)
	c.JSON(http.StatusCreated, utils.Ok(list, "Categories created"))
}

func (h *Handler) CatBulkDelete(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var payload struct {
		IDs []uint64 `json:"ids"`
	}
	c.ShouldBindJSON(&payload)
	ids := payload.IDs
	h.DB.Where("user_id = ? AND id IN ?", au.ID, ids).Delete(&models.Category{})
	c.JSON(http.StatusOK, utils.Ok(nil, "Categories deleted"))
}

func (h *Handler) CatGet(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var cat models.Category
	if err := h.DB.Where("user_id = ? AND id = ?", au.ID, id).First(&cat).Error; err != nil {
		c.JSON(http.StatusNotFound, utils.ErrResp("Category not found"))
		return
	}
	c.JSON(http.StatusOK, utils.Ok(cat, "Category retrieved"))
}

func (h *Handler) CatUpdate(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var body map[string]interface{}
	c.ShouldBindJSON(&body)
	body["user_id"] = au.ID
	h.DB.Model(&models.Category{}).Where("user_id = ? AND id = ?", au.ID, id).Updates(body)
	var cat models.Category
	h.DB.Where("user_id = ? AND id = ?", au.ID, id).First(&cat)
	c.JSON(http.StatusOK, utils.Ok(cat, "Category updated"))
}

func (h *Handler) CatDelete(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	h.DB.Where("user_id = ? AND id = ?", au.ID, id).Delete(&models.Category{})
	c.JSON(http.StatusOK, utils.Ok(nil, "Category deleted"))
}

// Transactions
func (h *Handler) TxnList(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var list []models.Transaction
	q := h.DB.Where("user_id = ?", au.ID)
	if t := c.Query("type"); t != "" {
		q = q.Where("type = ?", t)
	}
	if cur := c.Query("currency"); cur != "" {
		q = q.Where("currency = ?", cur)
	}
	q = q.Preload("Category").Order("date DESC, id DESC")
	if l := c.Query("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 {
			if n > 5000 {
				n = 5000
			}
			q = q.Limit(n)
		}
	}
	q.Find(&list)
	c.JSON(http.StatusOK, utils.Ok(list, "Transactions retrieved"))
}

func (h *Handler) TxnExport(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var list []models.Transaction
	h.DB.Where("user_id = ?", au.ID).Preload("Category").Find(&list)
	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", "attachment; filename=transactions.csv")
	w := csv.NewWriter(c.Writer)
	w.Write([]string{"id", "date", "type", "amount", "currency", "category", "notes"})
	for _, t := range list {
		cat := ""
		if t.Category != nil {
			cat = t.Category.Name
		}
		notes := ""
		if t.Notes != nil {
			notes = *t.Notes
		}
		w.Write([]string{strconv.FormatUint(t.ID, 10), t.Date, t.Type, t.Amount, t.Currency, cat, notes})
	}
	w.Flush()
}

func (h *Handler) TxnCreate(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var body struct {
		CategoryID *uint64 `json:"category_id"`
		Amount     string  `json:"amount"`
		Currency   string  `json:"currency"`
		Type       string  `json:"type"`
		Date       string  `json:"date"`
		Notes      string  `json:"notes"`
	}
	c.ShouldBindJSON(&body)
	if body.Currency == "" {
		body.Currency = "USD"
	}
	txn := models.Transaction{UserID: au.ID, CategoryID: body.CategoryID, Amount: body.Amount, Currency: body.Currency, Type: body.Type, Date: body.Date}
	if body.Notes != "" {
		n := body.Notes
		txn.Notes = &n
	}
	h.DB.Create(&txn)
	c.JSON(http.StatusCreated, utils.Ok(txn, "Transaction created"))
}

func (h *Handler) TxnBulk(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var payload struct {
		Items []struct {
			CategoryID *uint64 `json:"category_id"`
			Amount     string  `json:"amount"`
			Currency   string  `json:"currency"`
			Type       string  `json:"type"`
			Date       string  `json:"date"`
			Notes      string  `json:"notes"`
		} `json:"items"`
	}
	c.ShouldBindJSON(&payload)
	bodies := payload.Items
	var list []models.Transaction
	for _, b := range bodies {
		cur := b.Currency
		if cur == "" {
			cur = "USD"
		}
		txn := models.Transaction{UserID: au.ID, CategoryID: b.CategoryID, Amount: b.Amount, Currency: cur, Type: b.Type, Date: b.Date}
		if b.Notes != "" {
			n := b.Notes
			txn.Notes = &n
		}
		list = append(list, txn)
	}
	h.DB.Create(&list)
	c.JSON(http.StatusCreated, utils.Ok(list, "Transactions created"))
}

func (h *Handler) TxnBulkDelete(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var payload struct {
		IDs []uint64 `json:"ids"`
	}
	c.ShouldBindJSON(&payload)
	ids := payload.IDs
	h.DB.Where("user_id = ? AND id IN ?", au.ID, ids).Delete(&models.Transaction{})
	c.JSON(http.StatusOK, utils.Ok(nil, "Transactions deleted"))
}

func (h *Handler) TxnGet(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var txn models.Transaction
	if err := h.DB.Where("user_id = ? AND id = ?", au.ID, id).Preload("Category").First(&txn).Error; err != nil {
		c.JSON(http.StatusNotFound, utils.ErrResp("Transaction not found"))
		return
	}
	c.JSON(http.StatusOK, utils.Ok(txn, "Transaction retrieved"))
}

func (h *Handler) TxnUpdate(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var body map[string]interface{}
	c.ShouldBindJSON(&body)
	delete(body, "user_id")
	h.DB.Model(&models.Transaction{}).Where("user_id = ? AND id = ?", au.ID, id).Updates(body)
	var txn models.Transaction
	h.DB.Where("user_id = ? AND id = ?", au.ID, id).First(&txn)
	c.JSON(http.StatusOK, utils.Ok(txn, "Transaction updated"))
}

func (h *Handler) TxnDelete(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	h.DB.Where("user_id = ? AND id = ?", au.ID, id).Delete(&models.Transaction{})
	c.JSON(http.StatusOK, utils.Ok(nil, "Transaction deleted"))
}

// Budgets
func (h *Handler) BudgetList(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var list []models.Budget
	h.DB.Where("user_id = ?", au.ID).Find(&list)
	c.JSON(http.StatusOK, utils.Ok(list, "Budgets retrieved"))
}

func (h *Handler) BudgetCreate(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var body struct {
		CategoryID  *uint64 `json:"category_id"`
		LimitAmount string  `json:"limit_amount"`
		Currency    string  `json:"currency"`
		StartDate   string  `json:"start_date"`
		EndDate     string  `json:"end_date"`
	}
	c.ShouldBindJSON(&body)
	if body.Currency == "" {
		body.Currency = "USD"
	}
	b := models.Budget{UserID: au.ID, CategoryID: body.CategoryID, LimitAmount: body.LimitAmount, Currency: body.Currency, StartDate: body.StartDate, EndDate: body.EndDate}
	h.DB.Create(&b)
	c.JSON(http.StatusCreated, utils.Ok(b, "Budget created"))
}

func (h *Handler) BudgetBulk(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var payload struct {
		Items []struct {
			CategoryID  *uint64 `json:"category_id"`
			LimitAmount string  `json:"limit_amount"`
			Currency    string  `json:"currency"`
			StartDate   string  `json:"start_date"`
			EndDate     string  `json:"end_date"`
		} `json:"items"`
	}
	c.ShouldBindJSON(&payload)
	bodies := payload.Items
	var list []models.Budget
	for _, b := range bodies {
		cur := b.Currency
		if cur == "" {
			cur = "USD"
		}
		list = append(list, models.Budget{UserID: au.ID, CategoryID: b.CategoryID, LimitAmount: b.LimitAmount, Currency: cur, StartDate: b.StartDate, EndDate: b.EndDate})
	}
	h.DB.Create(&list)
	c.JSON(http.StatusCreated, utils.Ok(list, "Budgets created"))
}

func (h *Handler) BudgetBulkDelete(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var payload struct {
		IDs []uint64 `json:"ids"`
	}
	c.ShouldBindJSON(&payload)
	ids := payload.IDs
	h.DB.Where("user_id = ? AND id IN ?", au.ID, ids).Delete(&models.Budget{})
	c.JSON(http.StatusOK, utils.Ok(nil, "Budgets deleted"))
}

func (h *Handler) BudgetGet(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var b models.Budget
	if err := h.DB.Where("user_id = ? AND id = ?", au.ID, id).First(&b).Error; err != nil {
		c.JSON(http.StatusNotFound, utils.ErrResp("Budget not found"))
		return
	}
	c.JSON(http.StatusOK, utils.Ok(b, "Budget retrieved"))
}

func (h *Handler) BudgetUpdate(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var body map[string]interface{}
	c.ShouldBindJSON(&body)
	delete(body, "user_id")
	h.DB.Model(&models.Budget{}).Where("user_id = ? AND id = ?", au.ID, id).Updates(body)
	var b models.Budget
	h.DB.Where("user_id = ? AND id = ?", au.ID, id).First(&b)
	c.JSON(http.StatusOK, utils.Ok(b, "Budget updated"))
}

func (h *Handler) BudgetDelete(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	h.DB.Where("user_id = ? AND id = ?", au.ID, id).Delete(&models.Budget{})
	c.JSON(http.StatusOK, utils.Ok(nil, "Budget deleted"))
}

// Goals
func (h *Handler) GoalList(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var list []models.Goal
	h.DB.Where("user_id = ?", au.ID).Find(&list)
	c.JSON(http.StatusOK, utils.Ok(list, "Goals retrieved"))
}

func (h *Handler) GoalCreate(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var body struct {
		Name          string  `json:"name"`
		TargetAmount  string  `json:"target_amount"`
		CurrentAmount string  `json:"current_amount"`
		Currency      string  `json:"currency"`
		Deadline      *string `json:"deadline"`
	}
	c.ShouldBindJSON(&body)
	if body.Currency == "" {
		body.Currency = "USD"
	}
	if body.CurrentAmount == "" {
		body.CurrentAmount = "0"
	}
	g := models.Goal{UserID: au.ID, Name: body.Name, TargetAmount: body.TargetAmount, CurrentAmount: body.CurrentAmount, Currency: body.Currency, Deadline: body.Deadline}
	h.DB.Create(&g)
	c.JSON(http.StatusCreated, utils.Ok(g, "Goal created"))
}

func (h *Handler) GoalBulk(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var payload struct {
		Items []struct {
			Name          string  `json:"name"`
			TargetAmount  string  `json:"target_amount"`
			CurrentAmount string  `json:"current_amount"`
			Currency      string  `json:"currency"`
			Deadline      *string `json:"deadline"`
		} `json:"items"`
	}
	c.ShouldBindJSON(&payload)
	bodies := payload.Items
	var list []models.Goal
	for _, b := range bodies {
		cur := b.Currency
		if cur == "" {
			cur = "USD"
		}
		ca := b.CurrentAmount
		if ca == "" {
			ca = "0"
		}
		list = append(list, models.Goal{UserID: au.ID, Name: b.Name, TargetAmount: b.TargetAmount, CurrentAmount: ca, Currency: cur, Deadline: b.Deadline})
	}
	h.DB.Create(&list)
	c.JSON(http.StatusCreated, utils.Ok(list, "Goals created"))
}

func (h *Handler) GoalBulkDelete(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var payload struct {
		IDs []uint64 `json:"ids"`
	}
	c.ShouldBindJSON(&payload)
	ids := payload.IDs
	h.DB.Where("user_id = ? AND id IN ?", au.ID, ids).Delete(&models.Goal{})
	c.JSON(http.StatusOK, utils.Ok(nil, "Goals deleted"))
}

func (h *Handler) GoalGet(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var g models.Goal
	if err := h.DB.Where("user_id = ? AND id = ?", au.ID, id).First(&g).Error; err != nil {
		c.JSON(http.StatusNotFound, utils.ErrResp("Goal not found"))
		return
	}
	c.JSON(http.StatusOK, utils.Ok(g, "Goal retrieved"))
}

func (h *Handler) GoalUpdate(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var body map[string]interface{}
	c.ShouldBindJSON(&body)
	delete(body, "user_id")
	h.DB.Model(&models.Goal{}).Where("user_id = ? AND id = ?", au.ID, id).Updates(body)
	var g models.Goal
	h.DB.Where("user_id = ? AND id = ?", au.ID, id).First(&g)
	c.JSON(http.StatusOK, utils.Ok(g, "Goal updated"))
}

func (h *Handler) GoalDelete(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	h.DB.Where("user_id = ? AND id = ?", au.ID, id).Delete(&models.Goal{})
	c.JSON(http.StatusOK, utils.Ok(nil, "Goal deleted"))
}

// Recurring
func (h *Handler) RecList(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var list []models.RecurringTransaction
	h.DB.Where("user_id = ?", au.ID).Find(&list)
	c.JSON(http.StatusOK, utils.Ok(list, "Recurring retrieved"))
}

func (h *Handler) RecCreate(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var body struct {
		CategoryID    *uint64 `json:"category_id"`
		Amount        string  `json:"amount"`
		Currency      string  `json:"currency"`
		Type          string  `json:"type"`
		Frequency     string  `json:"frequency"`
		IntervalCount int     `json:"interval_count"`
		StartDate     string  `json:"start_date"`
		EndDate       *string `json:"end_date"`
		NextRunDate   string  `json:"next_run_date"`
		Notes         string  `json:"notes"`
		IsActive      *bool   `json:"is_active"`
	}
	c.ShouldBindJSON(&body)
	if body.Currency == "" {
		body.Currency = "USD"
	}
	if body.Frequency == "" {
		body.Frequency = "monthly"
	}
	if body.IntervalCount == 0 {
		body.IntervalCount = 1
	}
	nextRun := body.NextRunDate
	if nextRun == "" {
		nextRun = body.StartDate
	}
	isActive := true
	if body.IsActive != nil {
		isActive = *body.IsActive
	}
	rt := models.RecurringTransaction{UserID: au.ID, CategoryID: body.CategoryID, Amount: body.Amount, Currency: body.Currency, Type: body.Type, Frequency: body.Frequency, IntervalCount: body.IntervalCount, StartDate: body.StartDate, EndDate: body.EndDate, NextRunDate: nextRun, IsActive: isActive}
	if body.Notes != "" {
		n := body.Notes
		rt.Notes = &n
	}
	h.DB.Create(&rt)
	c.JSON(http.StatusCreated, utils.Ok(rt, "Recurring created"))
}

func (h *Handler) RecGenerate(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	today := time.Now().UTC().Format("2006-01-02")
	var rules []models.RecurringTransaction
	h.DB.Where("user_id = ? AND is_active = ? AND next_run_date <= ?", au.ID, true, today).Find(&rules)
	createdCount := 0
	for i := range rules {
		rule := &rules[i]
		cursor := dateOnly(rule.NextRunDate)
		interval := rule.IntervalCount
		if interval < 1 {
			interval = 1
		}
		var lastRun *string
		guard := 0
		for cursor <= today && guard < 1000 {
			guard++
			if rule.EndDate != nil && cursor > *rule.EndDate {
				break
			}
			// create transaction
			notes := rule.Notes
			txn := models.Transaction{UserID: au.ID, CategoryID: rule.CategoryID, Amount: rule.Amount, Currency: rule.Currency, Type: rule.Type, Date: cursor, Notes: notes}
			h.DB.Create(&txn)
			createdCount++
			c := cursor
			lastRun = &c
			cursor = advanceRecurringDate(cursor, rule.Frequency, interval)
		}
		pastEnd := false
		if rule.EndDate != nil && cursor > *rule.EndDate {
			pastEnd = true
		}
		updates := map[string]interface{}{"next_run_date": cursor}
		if lastRun != nil {
			updates["last_run_date"] = *lastRun
		}
		if pastEnd {
			updates["is_active"] = false
		}
		h.DB.Model(&models.RecurringTransaction{}).Where("id = ?", rule.ID).Updates(updates)
	}
	c.JSON(http.StatusOK, utils.Ok(map[string]interface{}{"createdCount": createdCount}, "Generated"))
}

func advanceRecurringDate(isoDate, frequency string, count int) string {
	date := parseISODate(isoDate)
	n := count
	if n < 1 {
		n = 1
	}
	switch frequency {
	case "daily":
		date = date.AddDate(0, 0, n)
	case "weekly":
		date = date.AddDate(0, 0, 7*n)
	case "yearly":
		date = date.AddDate(n, 0, 0)
	case "monthly":
		fallthrough
	default:
		date = date.AddDate(0, n, 0)
	}
	return date.Format("2006-01-02")
}

func parseISODate(s string) time.Time {
	s = dateOnly(s)
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Now().UTC()
	}
	return t
}

func dateOnly(s string) string {
	if len(s) >= 10 {
		return s[:10]
	}
	return s
}

func (h *Handler) RecBulk(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var payload struct {
		Items []struct {
			CategoryID    *uint64 `json:"category_id"`
			Amount        string  `json:"amount"`
			Currency      string  `json:"currency"`
			Type          string  `json:"type"`
			Frequency     string  `json:"frequency"`
			IntervalCount int     `json:"interval_count"`
			StartDate     string  `json:"start_date"`
			EndDate       *string `json:"end_date"`
			NextRunDate   string  `json:"next_run_date"`
			Notes         string  `json:"notes"`
			IsActive      *bool   `json:"is_active"`
		} `json:"items"`
	}
	c.ShouldBindJSON(&payload)
	bodies := payload.Items
	var list []models.RecurringTransaction
	for _, b := range bodies {
		cur := b.Currency
		if cur == "" {
			cur = "USD"
		}
		ic := b.IntervalCount
		if ic == 0 {
			ic = 1
		}
		freq := b.Frequency
		if freq == "" {
			freq = "monthly"
		}
		nextRun := b.NextRunDate
		if nextRun == "" {
			nextRun = b.StartDate
		}
		isActive := true
		if b.IsActive != nil {
			isActive = *b.IsActive
		}
		rt := models.RecurringTransaction{UserID: au.ID, CategoryID: b.CategoryID, Amount: b.Amount, Currency: cur, Type: b.Type, Frequency: freq, IntervalCount: ic, StartDate: b.StartDate, EndDate: b.EndDate, NextRunDate: nextRun, IsActive: isActive}
		if b.Notes != "" {
			n := b.Notes
			rt.Notes = &n
		}
		list = append(list, rt)
	}
	h.DB.Create(&list)
	c.JSON(http.StatusCreated, utils.Ok(list, "Recurring created"))
}

func (h *Handler) RecBulkDelete(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	var payload struct {
		IDs []uint64 `json:"ids"`
	}
	c.ShouldBindJSON(&payload)
	ids := payload.IDs
	h.DB.Where("user_id = ? AND id IN ?", au.ID, ids).Delete(&models.RecurringTransaction{})
	c.JSON(http.StatusOK, utils.Ok(nil, "Recurring deleted"))
}

func (h *Handler) RecGet(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var rt models.RecurringTransaction
	if err := h.DB.Where("user_id = ? AND id = ?", au.ID, id).First(&rt).Error; err != nil {
		c.JSON(http.StatusNotFound, utils.ErrResp("Recurring not found"))
		return
	}
	c.JSON(http.StatusOK, utils.Ok(rt, "Recurring retrieved"))
}

func (h *Handler) RecUpdate(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var body map[string]interface{}
	c.ShouldBindJSON(&body)
	delete(body, "user_id")
	h.DB.Model(&models.RecurringTransaction{}).Where("user_id = ? AND id = ?", au.ID, id).Updates(body)
	var rt models.RecurringTransaction
	h.DB.Where("user_id = ? AND id = ?", au.ID, id).First(&rt)
	c.JSON(http.StatusOK, utils.Ok(rt, "Recurring updated"))
}

func (h *Handler) RecDelete(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	h.DB.Where("user_id = ? AND id = ?", au.ID, id).Delete(&models.RecurringTransaction{})
	c.JSON(http.StatusOK, utils.Ok(nil, "Recurring deleted"))
}

// ensure time import used
var _ = time.Now
