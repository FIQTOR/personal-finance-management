package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port                  string
	NodeEnv               string
	FrontendHost          string
	CORSOrigins           []string
	DBHost                string
	DBPort                string
	DBName                string
	DBUser                string
	DBPassword            string
	DBDialect             string
	AccessSecret          string
	RefreshSecret         string
	SessionSecret         string
	AccessTTLMin          int
	RefreshTTLDay         int
	RefreshTTLRememberDay int
	CookieSecure          bool
	CookieDomain          string
	AppName               string
	DebugErrors           bool
}

func Load() *Config {
	get := func(k, d string) string {
		if v := os.Getenv(k); v != "" {
			return v
		}
		return d
	}
	nodeEnv := get("NODE_ENV", "development")
	isProd := nodeEnv == "production"
	port := get("PORT", "4000")
	frontend := get("FRONTEND_HOST", "http://localhost:5173")
	corsRaw := get("CORS_ORIGINS", frontend)
	cors := []string{}
	for _, o := range strings.Split(corsRaw, ",") {
		o = strings.TrimSpace(o)
		if o != "" {
			cors = append(cors, o)
		}
	}
	cookieSecure := isProd
	if v := os.Getenv("COOKIE_SECURE"); v != "" {
		cookieSecure = v == "true"
	}
	accessTTL := 15
	if v := os.Getenv("ACCESS_TOKEN_TTL"); v != "" {
		// parse minutes-ish
		accessTTL = parseMinutes(v)
	}
	refreshTTL := 1
	if v := os.Getenv("REFRESH_TOKEN_TTL"); v != "" {
		refreshTTL = parseDays(v)
	}
	refreshRememberTTL := 30
	if v := os.Getenv("REFRESH_TOKEN_TTL_REMEMBER"); v != "" {
		refreshRememberTTL = parseDays(v)
	}
	return &Config{
		Port:                  port,
		NodeEnv:               nodeEnv,
		FrontendHost:          frontend,
		CORSOrigins:           cors,
		DBHost:                get("DB_HOST", "localhost"),
		DBPort:                get("DB_PORT", "3306"),
		DBName:                mustEnv("DB_NAME"),
		DBUser:                mustEnv("DB_USER"),
		DBPassword:            os.Getenv("DB_PASSWORD"),
		DBDialect:             get("DB_DIALECT", "mysql"),
		AccessSecret:          mustEnv("ACCESS_TOKEN_SECRET"),
		RefreshSecret:         mustEnv("REFRESH_TOKEN_SECRET"),
		SessionSecret:         os.Getenv("SESSION_SECRET"),
		AccessTTLMin:          accessTTL,
		RefreshTTLDay:         refreshTTL,
		RefreshTTLRememberDay: refreshRememberTTL,
		CookieSecure:          cookieSecure,
		CookieDomain:          os.Getenv("COOKIE_DOMAIN"),
		AppName:               get("APP_NAME", "App"),
		DebugErrors:           os.Getenv("DEBUG_ERRORS") == "true",
	}
}

func mustEnv(k string) string {
	v := os.Getenv(k)
	if strings.TrimSpace(v) == "" {
		// fail fast
		panic("missing env: " + k)
	}
	return v
}

func parseMinutes(s string) int {
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, "m") {
		n, _ := strconv.Atoi(strings.TrimSuffix(s, "m"))
		if n > 0 {
			return n
		}
	}
	if strings.HasSuffix(s, "h") {
		n, _ := strconv.Atoi(strings.TrimSuffix(s, "h"))
		if n > 0 {
			return n * 60
		}
	}
	if strings.HasSuffix(s, "d") {
		n, _ := strconv.Atoi(strings.TrimSuffix(s, "d"))
		if n > 0 {
			return n * 1440
		}
	}
	n, _ := strconv.Atoi(s)
	if n > 0 {
		return n
	}
	return 15
}

func parseDays(s string) int {
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, "d") {
		n, _ := strconv.Atoi(strings.TrimSuffix(s, "d"))
		if n > 0 {
			return n
		}
	}
	if strings.HasSuffix(s, "h") {
		n, _ := strconv.Atoi(strings.TrimSuffix(s, "h"))
		if n > 0 {
			return (n + 23) / 24
		}
	}
	n, _ := strconv.Atoi(s)
	if n > 0 {
		return n
	}
	return 1
}
