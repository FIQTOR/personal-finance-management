package main

import (
	"fmt"
	"log"
	"math/rand"

	"github.com/joho/godotenv"
	"github.com/personal-finance-management/backend/internal/config"
	"github.com/personal-finance-management/backend/internal/database"
	"github.com/personal-finance-management/backend/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}

	// Ensure admin user exists
	var user models.User
	if err := db.Where("email = ?", "admin@gmail.com").First(&user).Error; err != nil {
		hash, _ := bcrypt.GenerateFromPassword([]byte("Admin123!"), bcrypt.DefaultCost)
		user = models.User{
			Name:       "Administrator",
			Email:      "admin@gmail.com",
			Password:   string(hash),
			IsVerified: true,
		}
		if err := db.Create(&user).Error; err != nil {
			log.Fatalf("create user: %v", err)
		}
	}
	uid := user.ID
	fmt.Printf("Seeding for user %d (%s)\n", uid, user.Email)

	// Wipe existing finance data for this user
	db.Where("user_id = ?", uid).Delete(&models.Transaction{})
	db.Where("user_id = ?", uid).Delete(&models.Budget{})
	db.Where("user_id = ?", uid).Delete(&models.Goal{})
	db.Where("user_id = ?", uid).Delete(&models.RecurringTransaction{})
	db.Where("user_id = ?", uid).Delete(&models.Category{})
	db.Where("user_id = ?", uid).Delete(&models.UserActivity{})

	r := rand.New(rand.NewSource(42))

	// Categories
	type catDef struct {
		name  string
		ctype string
		color string
		icon  string
	}
	incomeCats := []catDef{
		{"Salary", "income", "#1fd37a", "briefcase"},
		{"Freelance", "income", "#28b8ff", "laptop"},
		{"Investment", "income", "#7c4bff", "trending-up"},
		{"Bonus", "income", "#ffc928", "gift"},
		{"Rental Income", "income", "#13d88f", "home"},
		{"Dividends", "income", "#9ad0ff", "coins"},
	}
	expenseCats := []catDef{
		{"Food & Dining", "expense", "#ff4a1c", "utensils"},
		{"Utilities & Bills", "expense", "#ff7a1a", "zap"},
		{"Transport", "expense", "#ffc928", "car"},
		{"Shopping", "expense", "#8b5cf6", "shopping-bag"},
		{"Entertainment", "expense", "#ff3d6e", "film"},
		{"Healthcare", "expense", "#13d88f", "heart"},
		{"Education", "expense", "#28b8ff", "book"},
		{"Travel", "expense", "#7c4bff", "plane"},
		{"Rent", "expense", "#d93a10", "building"},
		{"Subscriptions", "expense", "#a98bff", "repeat"},
		{"Groceries", "expense", "#1fd37a", "shopping-cart"},
		{"Insurance", "expense", "#6c6c76", "shield"},
	}
	allCats := append([]catDef{}, incomeCats...)
	allCats = append(allCats, expenseCats...)

	catID := map[string]uint64{}
	for _, c := range allCats {
		color := c.color
		icon := c.icon
		cat := models.Category{
			UserID: uid,
			Name:   c.name,
			Type:   c.ctype,
			Color:  &color,
			Icon:   &icon,
		}
		if err := db.Create(&cat).Error; err != nil {
			log.Fatalf("create category: %v", err)
		}
		catID[c.name] = cat.ID
	}

	// Monthly income/expense targets (fluctuating)
	months := []string{"2026-01", "2026-02", "2026-03", "2026-04", "2026-05", "2026-06", "2026-07", "2026-08", "2026-09", "2026-10", "2026-11", "2026-12"}
	// base income per month
	incomeBase := []float64{6200, 5800, 6500, 5900, 6300, 6000, 6800, 5700, 6400, 6100, 6900, 7200}
	// expense multiplier relative to income
	expenseRatio := []float64{0.62, 0.78, 0.58, 0.85, 0.60, 0.68, 0.55, 0.94, 0.61, 0.72, 0.56, 0.75}

	currencies := []string{"USD", "USD", "USD", "EUR", "USD", "IDR", "USD", "USD", "EUR", "USD"}

	dayOfMonth := func(m int, d int) string {
		// clamp day to 28
		if d > 28 {
			d = 28
		}
		return fmt.Sprintf("2026-%02d-%02d", m, d)
	}

	var txs []models.Transaction
	addTx := func(date, ttype, catName, currency string, amount float64, notes string) {
		cid := catID[catName]
		var cptr *uint64
		if cid != 0 {
			v := cid
			cptr = &v
		}
		n := notes
		np := &n
		if notes == "" {
			np = nil
		}
		txs = append(txs, models.Transaction{
			UserID:     uid,
			CategoryID: cptr,
			Amount:     fmt.Sprintf("%.2f", amount),
			Currency:   currency,
			Type:       ttype,
			Date:       date,
			Notes:      np,
		})
	}

	// Income transactions
	for mi := range months {
		mn := mi + 1
		// Salary
		addTx(dayOfMonth(mn, 1), "income", "Salary", "USD", incomeBase[mi]*0.72, "Monthly salary")
		// Freelance (0-2)
		nFreelance := 1 + r.Intn(2)
		for i := 0; i < nFreelance; i++ {
			addTx(dayOfMonth(mn, 5+r.Intn(20)), "income", "Freelance", pickCurrency(r, currencies), 200+r.Float64()*900, "Freelance project")
		}
		// Rental income monthly
		addTx(dayOfMonth(mn, 3), "income", "Rental Income", "USD", 800+r.Float64()*200, "Apartment rent received")
		// Investment sometimes
		if r.Float64() < 0.6 {
			addTx(dayOfMonth(mn, 15+r.Intn(10)), "income", "Investment", "USD", 100+r.Float64()*600, "Investment returns")
		}
		// Dividends quarterly
		if mn%3 == 0 {
			addTx(dayOfMonth(mn, 20), "income", "Dividends", "USD", 150+r.Float64()*400, "Quarterly dividends")
		}
		// Bonus in Mar, Jun, Dec
		if mn == 3 || mn == 6 || mn == 12 {
			addTx(dayOfMonth(mn, 25), "income", "Bonus", "USD", 1000+r.Float64()*2500, "Performance bonus")
		}
	}

	// Expense transactions
	expenseCategories := []string{"Food & Dining", "Utilities & Bills", "Transport", "Shopping", "Entertainment", "Healthcare", "Education", "Travel", "Rent", "Subscriptions", "Groceries", "Insurance"}
	// Rent monthly
	for mn := 1; mn <= 12; mn++ {
		addTx(dayOfMonth(mn, 2), "expense", "Rent", "USD", 1500+r.Float64()*200, "Monthly rent")
	}
	for mi := range months {
		mn := mi + 1
		targetExpense := incomeBase[mi] * expenseRatio[mi]
		spent := 0.0
		// groceries weekly-ish
		for w := 0; w < 4; w++ {
			amt := 80 + r.Float64()*120
			addTx(dayOfMonth(mn, 1+w*7), "expense", "Groceries", "USD", amt, "Weekly groceries")
			spent += amt
		}
		// food dining
		nFood := 6 + r.Intn(6)
		for i := 0; i < nFood; i++ {
			amt := 15 + r.Float64()*80
			addTx(dayOfMonth(mn, 1+r.Intn(27)), "expense", "Food & Dining", pickCurrency(r, currencies), amt, "Restaurant / cafe")
			spent += amt
		}
		// transport
		nTrans := 8 + r.Intn(6)
		for i := 0; i < nTrans; i++ {
			amt := 5 + r.Float64()*40
			addTx(dayOfMonth(mn, 1+r.Intn(27)), "expense", "Transport", "USD", amt, "Commute / fuel")
			spent += amt
		}
		// utilities monthly
		addTx(dayOfMonth(mn, 10), "expense", "Utilities & Bills", "USD", 120+r.Float64()*180, "Electricity & water")
		addTx(dayOfMonth(mn, 12), "expense", "Utilities & Bills", "USD", 40+r.Float64()*60, "Internet & phone")
		spent += 200
		// subscriptions
		addTx(dayOfMonth(mn, 5), "expense", "Subscriptions", "USD", 15+r.Float64()*40, "Streaming & apps")
		addTx(dayOfMonth(mn, 5), "expense", "Subscriptions", "EUR", 10+r.Float64()*25, "SaaS subscription")
		// shopping random
		nShop := 2 + r.Intn(4)
		for i := 0; i < nShop; i++ {
			amt := 30 + r.Float64()*250
			addTx(dayOfMonth(mn, 1+r.Intn(27)), "expense", "Shopping", pickCurrency(r, currencies), amt, "Online shopping")
			spent += amt
		}
		// entertainment
		nEnt := 2 + r.Intn(4)
		for i := 0; i < nEnt; i++ {
			amt := 20 + r.Float64()*120
			addTx(dayOfMonth(mn, 1+r.Intn(27)), "expense", "Entertainment", "USD", amt, "Movies / games")
			spent += amt
		}
		// healthcare occasional
		if r.Float64() < 0.4 {
			addTx(dayOfMonth(mn, 1+r.Intn(27)), "expense", "Healthcare", "USD", 50+r.Float64()*300, "Doctor / pharmacy")
		}
		// education occasional
		if r.Float64() < 0.3 {
			addTx(dayOfMonth(mn, 1+r.Intn(27)), "expense", "Education", "USD", 100+r.Float64()*500, "Course / books")
		}
		// insurance monthly
		addTx(dayOfMonth(mn, 8), "expense", "Insurance", "USD", 180+r.Float64()*60, "Health & life insurance")
		// extra fluctuation: big seasonal expenses
		if mn == 2 {
			addTx(dayOfMonth(mn, 14), "expense", "Shopping", "USD", 1600+r.Float64()*900, "Winter sale shopping spree")
		}
		if mn == 4 {
			addTx(dayOfMonth(mn, 18), "expense", "Healthcare", "USD", 900+r.Float64()*700, "Annual medical checkup")
			addTx(dayOfMonth(mn, 22), "expense", "Education", "USD", 800+r.Float64()*500, "Spring tuition")
		}
		if mn == 8 {
			addTx(dayOfMonth(mn, 10), "expense", "Travel", "USD", 1400+r.Float64()*1000, "Summer vacation extra")
			addTx(dayOfMonth(mn, 20), "expense", "Shopping", "USD", 700+r.Float64()*500, "Back to school shopping")
		}
		if mn == 10 {
			addTx(dayOfMonth(mn, 12), "expense", "Shopping", "USD", 1500+r.Float64()*1000, "Tech upgrade purchase")
			addTx(dayOfMonth(mn, 24), "expense", "Healthcare", "USD", 600+r.Float64()*500, "Dental treatment")
		}
		if mn == 12 {
			addTx(dayOfMonth(mn, 15), "expense", "Travel", "USD", 2200+r.Float64()*1800, "Holiday trip")
			addTx(dayOfMonth(mn, 20), "expense", "Shopping", "USD", 1300+r.Float64()*900, "Holiday gifts & decor")
			addTx(dayOfMonth(mn, 26), "expense", "Entertainment", "USD", 400+r.Float64()*300, "New Year celebration")
		}
		// travel in Jun, Aug, Dec
		if mn == 6 || mn == 8 || mn == 12 {
			addTx(dayOfMonth(mn, 15), "expense", "Travel", "USD", 600+r.Float64()*1800, "Vacation trip")
			addTx(dayOfMonth(mn, 18), "expense", "Travel", "EUR", 200+r.Float64()*600, "Hotel & transport")
		}
		// top up to target expense roughly
		_ = targetExpense
		_ = spent
		_ = expenseCategories
	}

	// Insert transactions in batches
	for i := 0; i < len(txs); i += 100 {
		end := i + 100
		if end > len(txs) {
			end = len(txs)
		}
		if err := db.Create(txs[i:end]).Error; err != nil {
			log.Fatalf("create transactions: %v", err)
		}
	}
	fmt.Printf("Inserted %d transactions\n", len(txs))

	// Budgets
	budgetLimits := map[string]float64{
		"Food & Dining":    600,
		"Utilities & Bills": 350,
		"Transport":        400,
		"Shopping":         500,
		"Entertainment":    300,
		"Healthcare":       400,
		"Education":        300,
		"Travel":           1500,
		"Rent":             1600,
		"Subscriptions":    120,
		"Groceries":        500,
		"Insurance":        250,
	}
	for name, limit := range budgetLimits {
		cid := catID[name]
		var cptr *uint64
		if cid != 0 {
			v := cid
			cptr = &v
		}
		b := models.Budget{
			UserID:      uid,
			CategoryID:  cptr,
			LimitAmount: fmt.Sprintf("%.2f", limit),
			Currency:    "USD",
			StartDate:   "2026-01-01",
			EndDate:     "2026-12-31",
		}
		if err := db.Create(&b).Error; err != nil {
			log.Fatalf("create budget: %v", err)
		}
	}

	// Goals
	goals := []models.Goal{
		{UserID: uid, Name: "Emergency Fund", TargetAmount: "20000.00", CurrentAmount: "8750.00", Currency: "USD", Deadline: strPtr("2026-12-31")},
		{UserID: uid, Name: "Summer Vacation", TargetAmount: "5000.00", CurrentAmount: "3240.00", Currency: "USD", Deadline: strPtr("2026-07-15")},
		{UserID: uid, Name: "New Laptop", TargetAmount: "2000.00", CurrentAmount: "1850.00", Currency: "USD", Deadline: strPtr("2026-06-30")},
		{UserID: uid, Name: "House Down Payment", TargetAmount: "60000.00", CurrentAmount: "14200.00", Currency: "USD", Deadline: strPtr("2028-12-31")},
		{UserID: uid, Name: "Retirement Savings", TargetAmount: "100000.00", CurrentAmount: "27500.00", Currency: "USD", Deadline: strPtr("2040-12-31")},
		{UserID: uid, Name: "Car Purchase", TargetAmount: "25000.00", CurrentAmount: "9800.00", Currency: "USD", Deadline: strPtr("2027-09-30")},
	}
	for _, g := range goals {
		if err := db.Create(&g).Error; err != nil {
			log.Fatalf("create goal: %v", err)
		}
	}

	// Recurring transactions
	recur := []models.RecurringTransaction{
		{UserID: uid, CategoryID: ptr(catID["Salary"]), Amount: "5200.00", Currency: "USD", Type: "income", Frequency: "monthly", IntervalCount: 1, StartDate: "2026-01-01", NextRunDate: "2027-01-01", IsActive: true, Notes: strPtr("Monthly salary deposit")},
		{UserID: uid, CategoryID: ptr(catID["Rent"]), Amount: "1550.00", Currency: "USD", Type: "expense", Frequency: "monthly", IntervalCount: 1, StartDate: "2026-01-01", NextRunDate: "2027-01-01", IsActive: true, Notes: strPtr("Monthly rent payment")},
		{UserID: uid, CategoryID: ptr(catID["Subscriptions"]), Amount: "14.99", Currency: "USD", Type: "expense", Frequency: "monthly", IntervalCount: 1, StartDate: "2026-01-01", NextRunDate: "2027-01-01", IsActive: true, Notes: strPtr("Streaming services")},
		{UserID: uid, CategoryID: ptr(catID["Subscriptions"]), Amount: "9.99", Currency: "EUR", Type: "expense", Frequency: "monthly", IntervalCount: 1, StartDate: "2026-01-01", NextRunDate: "2027-01-01", IsActive: true, Notes: strPtr("Cloud storage")},
		{UserID: uid, CategoryID: ptr(catID["Insurance"]), Amount: "210.00", Currency: "USD", Type: "expense", Frequency: "monthly", IntervalCount: 1, StartDate: "2026-01-01", NextRunDate: "2027-01-01", IsActive: true, Notes: strPtr("Insurance premium")},
		{UserID: uid, CategoryID: ptr(catID["Utilities & Bills"]), Amount: "60.00", Currency: "USD", Type: "expense", Frequency: "monthly", IntervalCount: 1, StartDate: "2026-01-01", NextRunDate: "2027-01-01", IsActive: true, Notes: strPtr("Internet & phone")},
		{UserID: uid, CategoryID: ptr(catID["Rental Income"]), Amount: "850.00", Currency: "USD", Type: "income", Frequency: "monthly", IntervalCount: 1, StartDate: "2026-01-01", NextRunDate: "2027-01-01", IsActive: true, Notes: strPtr("Tenant rent collection")},
		{UserID: uid, CategoryID: ptr(catID["Healthcare"]), Amount: "300.00", Currency: "USD", Type: "expense", Frequency: "monthly", IntervalCount: 3, StartDate: "2026-01-01", NextRunDate: "2026-04-01", IsActive: true, Notes: strPtr("Quarterly health checkup")},
	}
	for _, rc := range recur {
		if err := db.Create(&rc).Error; err != nil {
			log.Fatalf("create recurring: %v", err)
		}
	}

	// Activities
	acts := []models.UserActivity{
		{UserID: uid, ActivityType: "login", Status: "info", Description: strPtr("User signed in"), IPAddress: strPtr("127.0.0.1"), IsGeneral: false},
		{UserID: uid, ActivityType: "transaction_created", Status: "info", Description: strPtr("Added salary transaction"), IsGeneral: false},
		{UserID: uid, ActivityType: "budget_updated", Status: "info", Description: strPtr("Updated monthly budget limits"), IsGeneral: false},
		{UserID: uid, ActivityType: "goal_progress", Status: "info", Description: strPtr("Emergency fund reached 40%"), IsGeneral: false},
		{UserID: uid, ActivityType: "login", Status: "info", Description: strPtr("User signed in from new device"), IPAddress: strPtr("192.168.1.42"), IsGeneral: false},
		{UserID: uid, ActivityType: "export", Status: "info", Description: strPtr("Exported transactions to CSV"), IsGeneral: false},
		{UserID: uid, ActivityType: "settings_changed", Status: "info", Description: strPtr("Changed default currency to USD"), IsGeneral: false},
		{UserID: uid, ActivityType: "goal_created", Status: "info", Description: strPtr("Created new savings goal"), IsGeneral: false},
		{UserID: uid, ActivityType: "transaction_created", Status: "info", Description: strPtr("Recorded travel expense"), IsGeneral: false},
		{UserID: uid, ActivityType: "profile_updated", Status: "info", Description: strPtr("Updated profile avatar"), IsGeneral: false},
	}
	for _, a := range acts {
		if err := db.Create(&a).Error; err != nil {
			log.Fatalf("create activity: %v", err)
		}
	}

	// App settings
	db.Exec("DELETE FROM app_settings WHERE `key` IN (?,?)", "default_currency", "default_language")
	db.Save(&models.AppSetting{Key: "default_currency", Value: strPtr("USD")})
	db.Save(&models.AppSetting{Key: "default_language", Value: strPtr("en")})

	fmt.Println("Seed complete.")
}

func pickCurrency(r *rand.Rand, list []string) string {
	return list[r.Intn(len(list))]
}

func ptr(v uint64) *uint64 { return &v }

func strPtr(s string) *string { return &s }

var _ = gorm.Config{}
