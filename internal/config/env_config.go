package config

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"strings"
	"sync"

	"github.com/TejendraSinghBhandari/loksewa/pkg/logger"
	"github.com/joho/godotenv"
)

var (
	env  EnvData
	once sync.Once
)

type EnvData struct {
	// ---------- APPLICATION CONFIG  ----------
	CatalogPort string `env:"CATALOG_PORT" default:"4000"`
	GinMode     string `env:"CATALOG_GIN_MODE" default:"debug"`

	// ---------- POSTGRES CONFIG  ----------
	PostgresUrl string `env:"CATALOG_POSTGRES_URL"`

	// ---------- REDIS CONFIG ----------
	RedisAddr     string `env:"CATALOG_REDIS_ADDR"`
	RedisPassword string `env:"CATALOG_REDIS_PASSWORD"`
	RedisDB       string `env:"CATALOG_REDIS_DB"`

	// ---------- SWAGGER CONFIG ----------
	SwaggerEnabled string `env:"SWAGGER_ENABLED" default:"true"`

	// ---------- CENTRAL SSO / OAUTH CONFIG ----------
	CentralAuthorizeURL string `env:"CATALOG_CENTRAL_AUTHORIZE_URL" default:"http://localhost:42069/authorize"`
	CentralTokenURL     string `env:"CATALOG_CENTRAL_TOKEN_URL" default:"http://localhost:42069/token"`
	CentralUserInfoURL  string `env:"CATALOG_CENTRAL_USERINFO_URL" default:"http://localhost:42069/userinfo"`
	CentralLogoutURL    string `env:"CATALOG_CENTRAL_LOGOUT_URL" default:"http://localhost:42069/oauth/logout"`
	CentralJWKSEndpoint string `env:"CATALOG_CENTRAL_JWKS_URL"`
	CentralClientID     string `env:"CATALOG_CENTRAL_CLIENT_ID" default:""`
	CentralClientSecret string `env:"CATALOG_CENTRAL_CLIENT_SECRET" default:""`
	CentralRedirectURL  string `env:"CATALOG_CALLBACK_URL" default:"http://localhost:4040/oauth/callback"`
	CentralScopes       string `env:"CATALOG_CENTRAL_SCOPES" default:"openid,profile,offline_access"`

	// ---------- JWKS ----------
	JWKSRefreshInterval string `env:"CATALOG_JWKS_REFRESH_INTERVAL" default:"3600"`

	// ---------- STATE ----------
	StateTTL string `env:"CATALOG_STATE_TTL_SECONDS" default:"300"`

	// ---------- COOKIE SETTINGS ----------
	RefreshCookieName string `env:"CATALOG_REFRESH_COOKIE_NAME" default:"catalog_refresh_token"`
	CookieDomain      string `env:"CATALOG_COOKIE_DOMAIN" default:"localhost"`
	CookieSecure      string `env:"CATALOG_COOKIE_SECURE" default:"false"`

	// ---------- TOKEN LIFETIMES ----------
	AccessTokenExpirySeconds  string `env:"CATALOG_ACCESS_TOKEN_EXPIRY_SECONDS" default:"900"`
	RefreshTokenExpirySeconds string `env:"CATALOG_REFRESH_TOKEN_EXPIRY_SECONDS" default:"604800"`
}

func init() {
	once.Do(initializeEnv)
}

func initializeEnv() {
	loadEnvFile()
	env = loadEnvWithDefaults()
}

func loadEnvFile() {
	if _, err := os.Stat(".env"); err == nil {
		if err := godotenv.Load(); err != nil {
			logger.Get().Warn(context.TODO(), fmt.Sprintf("Unable to load .env file: %v", err))
		} else {
			logger.Get().Info(context.TODO(), "Loaded .env file successfully")
		}
	} else {
		logger.Get().Info(context.TODO(), "No .env file found, using environment variables or defaults")
	}
}

// Load environment variables with reflection-based default fallback
func loadEnvWithDefaults() EnvData {
	var config EnvData
	configType := reflect.TypeFor[EnvData]()
	configValue := reflect.ValueOf(&config).Elem()

	for i := range configType.NumField() {
		field := configType.Field(i)
		fieldValue := configValue.Field(i)

		// Skip unexported fields
		if !fieldValue.CanSet() {
			continue
		}

		envKey := field.Tag.Get("env")
		defaultValue := field.Tag.Get("default")

		// Get value from environment or use default
		value := getEnvOrDefault(envKey, defaultValue)
		fieldValue.SetString(value)
	}

	return config
}

// Get environment variable or return default value
func getEnvOrDefault(envKey, defaultValue string) string {
	if envKey == "" {
		return defaultValue
	}

	if value := os.Getenv(envKey); value != "" {
		return value
	}

	return defaultValue
}

// Direct property accessors for better performance and type safety
func GetCatalogPort() string {
	return env.CatalogPort
}

func GetGinMode() string {
	return env.GinMode
}

func GetPostgresUrl() string {
	return env.PostgresUrl
}

// (google oauth config removed)

// ---------- REDIS CONFIG ----------
func GetRedisAddr() string {
	return env.RedisAddr
}

func GetRedisPassword() string {
	return env.RedisPassword
}

func GetRedisDB() string {
	return env.RedisDB
}

// ---------- CENTRAL SSO CONFIG ----------
func GetCentralAuthorizeURL() string {
	return env.CentralAuthorizeURL
}

func GetCentralTokenURL() string {
	return env.CentralTokenURL
}

func GetCentralUserInfoURL() string {
	return env.CentralUserInfoURL
}

func GetCentralLogoutURL() string {
	return env.CentralLogoutURL
}

func GetCentralClientID() string {
	return env.CentralClientID
}

func GetCentralClientSecret() string {
	return env.CentralClientSecret
}

func GetCentralRedirectURL() string {
	return env.CentralRedirectURL
}

func GetCentralScopes() []string {
	return strings.Split(env.CentralScopes, ",")
}

func GetCentralJWKSEndpoint() string {
	return env.CentralJWKSEndpoint
}

func GetJWKSRefreshInterval() string {
	return env.JWKSRefreshInterval
}

// ---------- STATE ----------

func GetStateTTL() string {
	return env.StateTTL
}

// ---------- COOKIE SETTINGS ----------
func GetRefreshCookieName() string {
	return env.RefreshCookieName
}

func GetCookieDomain() string {
	return env.CookieDomain
}

func GetCookieSecure() string {
	return env.CookieSecure
}

// ---------- TOKEN LIFETIMES ----------
func GetAccessTokenExpirySeconds() string {
	return env.AccessTokenExpirySeconds
}

func GetRefreshTokenExpirySeconds() string {
	return env.RefreshTokenExpirySeconds
}

// ---------- SWAGGER CONFIG ----------
func GetSwaggerEnabled() string {
	return env.SwaggerEnabled
}
