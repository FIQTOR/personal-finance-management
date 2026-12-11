package handlers

import (
	"math"
	"net/http"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/personal-finance-management/backend/internal/middleware"
	"github.com/personal-finance-management/backend/internal/models"
	"github.com/personal-finance-management/backend/internal/utils"
)

func resolvePeriodDays(period, timeRange string) int {
	m := map[string]int{
		"7d": 7, "30d": 30, "90d": 90, "1y": 365,
		"7days": 7, "14days": 14, "30days": 30, "90days": 90, "1year": 365,
	}
	if v, ok := m[period]; ok {
		return v
	}
	if v, ok := m[timeRange]; ok {
		return v
	}
	return 3650
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func (h *Handler) DashboardAnalytics(c *gin.Context) {
	au := middleware.GetAuthUser(c)
	period := c.Query("period")
	timeRange := c.Query("timeRange")
	days := resolvePeriodDays(period, timeRange)

	now := time.Now().UTC()
	periodStart := now.AddDate(0, 0, -days)
	periodStartStr := periodStart.Format("2006-01-02")
	last24h := now.Add(-24 * time.Hour)

	var (
		totalUsers, activeUsers, blockedUsers, verifiedUsers, newUsers int64
		transactions                                                   []models.Transaction
		budgets                                                        []models.Budget
		goals                                                          []models.Goal
		activities                                                     []models.UserActivity
		currentUser                                                    models.User
	)
	var wg sync.WaitGroup
	run := func(fn func()) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fn()
		}()
	}
	run(func() { h.DB.Model(&models.User{}).Count(&totalUsers) })
	run(func() {
		h.DB.Model(&models.UserActivity{}).Distinct("user_id").Where("created_at >= ?", last24h).Count(&activeUsers)
	})
	run(func() { h.DB.Model(&models.User{}).Where("is_blocked = ?", true).Count(&blockedUsers) })
	run(func() { h.DB.Model(&models.User{}).Where("is_verified = ?", true).Count(&verifiedUsers) })
	run(func() { h.DB.Model(&models.User{}).Where("created_at >= ?", periodStart).Count(&newUsers) })
	run(func() {
		h.DB.Where("user_id = ? AND date >= ?", au.ID, periodStartStr).Preload("Category").Order("date ASC").Find(&transactions)
	})
	run(func() {
		h.DB.Where("user_id = ? AND end_date >= ?", au.ID, periodStartStr).Find(&budgets)
	})
	run(func() {
		h.DB.Where("user_id = ?", au.ID).Find(&goals)
	})
	run(func() {
		h.DB.Where("user_id = ?", au.ID).Order("created_at DESC").Limit(8).Find(&activities)
	})
	run(func() {
		h.DB.First(&currentUser, au.ID)
	})
	wg.Wait()

	totalIncome := 0.0
	totalExpense := 0.0
	expensesByCategory := map[string]float64{}
	spentByCategory := map[uint64]float64{}
	monthlyMap := map[string]struct {
		income  float64
		expense float64
	}{}

	for _, t := range transactions {
		amount, _ := strconv.ParseFloat(t.Amount, 64)
		monthKey := t.Date
		if len(monthKey) >= 7 {
			monthKey = monthKey[:7]
		}
		if _, ok := monthlyMap[monthKey]; !ok {
			monthlyMap[monthKey] = struct {
				income  float64
				expense float64
			}{}
		}
		v := monthlyMap[monthKey]
		if t.Type == "income" {
			totalIncome += amount
			v.income += amount
		} else {
			totalExpense += amount
			v.expense += amount
			catName := "Uncategorized"
			if t.Category != nil && t.Category.Name != "" {
				catName = t.Category.Name
			}
			expensesByCategory[catName] += amount
			if t.CategoryID != nil {
				spentByCategory[*t.CategoryID] += amount
			}
		}
		monthlyMap[monthKey] = v
	}

	totalBudgetLimit := 0.0
	budgetSpent := 0.0
	for _, b := range budgets {
		limit, _ := strconv.ParseFloat(b.LimitAmount, 64)
		totalBudgetLimit += limit
		if b.CategoryID != nil {
			budgetSpent += spentByCategory[*b.CategoryID]
		}
	}
	budgetUsagePercent := 0
	if totalBudgetLimit > 0 {
		pct := (budgetSpent / totalBudgetLimit) * 100
		if pct > 100 {
			pct = 100
		}
		budgetUsagePercent = int(math.Round(pct))
	}

	currentSavedAmount := 0.0
	totalTargetSavings := 0.0
	for _, g := range goals {
		cur, _ := strconv.ParseFloat(g.CurrentAmount, 64)
		tgt, _ := strconv.ParseFloat(g.TargetAmount, 64)
		currentSavedAmount += cur
		totalTargetSavings += tgt
	}

	// monthly trends sorted by month key
	keys := make([]string, 0, len(monthlyMap))
	for k := range monthlyMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	monthlyTrends := make([]map[string]interface{}, 0, len(keys))
	for _, k := range keys {
		v := monthlyMap[k]
		monthLabel := k
		if t, err := time.Parse("2006-01", k); err == nil {
			monthLabel = t.Format("Jan 2006")
		}
		monthlyTrends = append(monthlyTrends, map[string]interface{}{
			"month":   monthLabel,
			"income":  round2(v.income),
			"expense": round2(v.expense),
		})
	}

	recentActivities := make([]map[string]interface{}, 0, len(activities))
	for _, a := range activities {
		desc := ""
		if a.Description != nil {
			desc = *a.Description
		}
		recentActivities = append(recentActivities, map[string]interface{}{
			"id":            a.ID,
			"activity_type": a.ActivityType,
			"description":   desc,
			"created_at":    a.CreatedAt,
			"user":          map[string]interface{}{"name": currentUser.Name},
		})
	}

	verificationRate := 0
	if totalUsers > 0 {
		verificationRate = int(math.Round(float64(verifiedUsers) / float64(totalUsers) * 100))
	}

	c.JSON(http.StatusOK, utils.Ok(map[string]interface{}{
		"summary": map[string]interface{}{
			"totalIncome":        round2(totalIncome),
			"totalExpense":       round2(totalExpense),
			"netBalance":         round2(totalIncome - totalExpense),
			"budgetUsagePercent": budgetUsagePercent,
			"totalBudgetLimit":   round2(totalBudgetLimit),
			"currentSavedAmount": round2(currentSavedAmount),
			"totalTargetSavings": round2(totalTargetSavings),
			"totalUsers":         totalUsers,
		},
		"monthlyTrends":      monthlyTrends,
		"expensesByCategory": expensesByCategory,
		"recentActivities":   recentActivities,
		"users": map[string]interface{}{
			"total":            totalUsers,
			"active":           activeUsers,
			"blocked":          blockedUsers,
			"verified":         verifiedUsers,
			"newInPeriod":      newUsers,
			"verificationRate": verificationRate,
		},
	}, "Dashboard analytics retrieved successfully"))
}

func (h *Handler) ExportDatabase(c *gin.Context) {
	c.JSON(http.StatusOK, utils.Ok(nil, "Export not implemented"))
}
