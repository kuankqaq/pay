package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort      int
	DBHost          string
	DBPort          int
	DBUser          string
	DBPassword      string
	DBName          string
	DBSSLMode       string
	RedisAddr       string
	RedisPassword   string
	RedisDB         int
	JWTSecret       string
	CheckoutSecret  string
	EncryptKey      string // AES-256 key for encrypting notify_secret
	CheckoutBaseURL string
	OrderExpireMins int
	SSOIssuer       string
	SSOClientID     string
	SSORedirectURI  string
	SSOScope        string
}

func Load() *Config {
	_ = godotenv.Load() // 自动加载 .env 文件，忽略文件不存在的错误

	return &Config{
		ServerPort:      getEnvInt("SERVER_PORT", 8080),
		DBHost:          getEnv("DB_HOST", "localhost"),
		DBPort:          getEnvInt("DB_PORT", 5432),
		DBUser:          getEnv("DB_USER", "postgres"),
		DBPassword:      getEnv("DB_PASSWORD", ""),
		DBName:          getEnv("DB_NAME", "points_pay"),
		DBSSLMode:       getEnv("DB_SSLMODE", "disable"),
		RedisAddr:       getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:   getEnv("REDIS_PASSWORD", ""),
		RedisDB:         getEnvInt("REDIS_DB", 0),
		JWTSecret:       getEnv("JWT_SECRET", "change-me-in-production"),
		CheckoutSecret:  getEnv("CHECKOUT_SECRET", "change-me-checkout-secret"),
		EncryptKey:      getEnv("ENCRYPT_KEY", "0123456789abcdef0123456789abcdef"),
		CheckoutBaseURL: getEnv("CHECKOUT_BASE_URL", "http://localhost:5173"),
		OrderExpireMins: getEnvInt("ORDER_EXPIRE_MINS", 15),
		SSOIssuer:       getEnv("SSO_ISSUER", "http://localhost:6001"),
		SSOClientID:     getEnv("SSO_CLIENT_ID", "points-pay"),
		SSORedirectURI:  getEnv("SSO_REDIRECT_URI", "http://localhost:8080/api/v1/user/sso/callback"),
		SSOScope:        getEnv("SSO_SCOPE", "openid profile email"),
	}
}

func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=UTC",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode,
	)
}

func (c *Config) RedisOptions() (addr, password string, db int) {
	return c.RedisAddr, c.RedisPassword, c.RedisDB
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil {
			return n
		}
	}
	return fallback
}
