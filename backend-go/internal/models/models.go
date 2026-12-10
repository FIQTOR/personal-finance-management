package models

import "time"

type User struct {
	ID              uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Name            string     `gorm:"not null" json:"name"`
	Email           string     `gorm:"unique;not null" json:"email"`
	AvatarURL       *string    `json:"avatar_url"`
	Password        string     `gorm:"not null" json:"-"`
	LastPasswordChg *time.Time `json:"-"`
	GoogleID        *string    `json:"-"`
	IsVerified      bool       `json:"is_verified"`
	IsBlocked       bool       `json:"is_blocked"`
	BlockedAt       *time.Time `json:"blocked_at"`
	RoleID          *uint64    `json:"role_id"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	CreatedBy       *uint64    `json:"-"`
	UpdatedBy       *uint64    `json:"-"`
	DeletedAt       *time.Time `json:"deleted_at"`
	DeletedBy       *uint64    `json:"-"`
	Role            *Role      `gorm:"foreignKey:RoleID" json:"role,omitempty"`
}

func (User) TableName() string { return "users" }

type Role struct {
	ID          uint64       `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string       `gorm:"not null" json:"name"`
	Description *string      `json:"description"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	Permissions []Permission `gorm:"many2many:role_permissions" json:"permissions,omitempty"`
}

func (Role) TableName() string { return "roles" }

type Permission struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string    `gorm:"not null" json:"name"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Permission) TableName() string { return "permissions" }

type RolePermission struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	RoleID       uint64    `json:"role_id"`
	PermissionID uint64    `json:"permission_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (RolePermission) TableName() string { return "role_permissions" }

type UserSession struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint64    `json:"user_id"`
	TokenHash string    `json:"token_hash"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (UserSession) TableName() string { return "user_sessions" }

type UserActivity struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       uint64    `json:"user_id"`
	ActivityType string    `gorm:"column:activity_type" json:"activity_type"`
	Status       string    `gorm:"column:status;default:info" json:"status"`
	Description  *string   `json:"description"`
	IPAddress    *string   `gorm:"column:ip_address" json:"ip_address"`
	UserAgent    *string   `gorm:"column:user_agent" json:"user_agent"`
	IsGeneral    bool      `gorm:"column:is_general;default:true" json:"is_general"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (UserActivity) TableName() string { return "user_activities" }

type VerificationToken struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint64    `json:"user_id"`
	TokenHash string    `json:"token_hash"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

func (VerificationToken) TableName() string { return "verification_tokens" }

type ResetPasswordToken struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint64    `json:"user_id"`
	TokenHash string    `json:"token_hash"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

func (ResetPasswordToken) TableName() string { return "reset_password_tokens" }

type Category struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint64    `json:"user_id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Icon      *string   `json:"icon"`
	Color     *string   `json:"color"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Category) TableName() string { return "categories" }

type Transaction struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     uint64    `json:"user_id"`
	CategoryID *uint64   `json:"category_id"`
	Amount     string    `gorm:"type:decimal(15,2)" json:"amount"`
	Currency   string    `json:"currency"`
	Type       string    `json:"type"`
	Date       string    `gorm:"type:date" json:"date"`
	Notes      *string   `json:"notes"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Category   *Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}

func (Transaction) TableName() string { return "transactions" }

type Budget struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      uint64    `json:"user_id"`
	CategoryID  *uint64   `json:"category_id"`
	LimitAmount string    `gorm:"type:decimal(15,2)" json:"limit_amount"`
	Currency    string    `json:"currency"`
	StartDate   string    `gorm:"type:date" json:"start_date"`
	EndDate     string    `gorm:"type:date" json:"end_date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Budget) TableName() string { return "budgets" }

type Goal struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID        uint64    `json:"user_id"`
	Name          string    `json:"name"`
	TargetAmount  string    `gorm:"type:decimal(15,2)" json:"target_amount"`
	CurrentAmount string    `gorm:"type:decimal(15,2)" json:"current_amount"`
	Currency      string    `json:"currency"`
	Deadline      *string   `gorm:"type:date" json:"deadline"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (Goal) TableName() string { return "goals" }

type RecurringTransaction struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID        uint64    `json:"user_id"`
	CategoryID    *uint64   `json:"category_id"`
	Amount        string    `gorm:"type:decimal(15,2)" json:"amount"`
	Currency      string    `json:"currency"`
	Type          string    `json:"type"`
	Frequency     string    `json:"frequency"`
	IntervalCount int       `gorm:"column:interval_count;default:1" json:"interval_count"`
	StartDate     string    `gorm:"type:date" json:"start_date"`
	EndDate       *string   `gorm:"type:date" json:"end_date"`
	NextRunDate   string    `gorm:"column:next_run_date;type:date" json:"next_run_date"`
	LastRunDate   *string   `gorm:"column:last_run_date;type:date" json:"last_run_date"`
	Notes         *string   `json:"notes"`
	IsActive      bool      `gorm:"column:is_active;default:true" json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (RecurringTransaction) TableName() string { return "recurring_transactions" }

type AppSetting struct {
	Key   string  `gorm:"primaryKey" json:"key"`
	Value *string `json:"value"`
}

func (AppSetting) TableName() string { return "app_settings" }

type UserPreference struct {
	ID       uint64 `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID   uint64 `json:"user_id"`
	Theme    string `json:"theme"`
	Language string `json:"language"`
}

func (UserPreference) TableName() string { return "user_preferences" }
