package config

import (
	"errors"
	"strconv"
)

type Config struct {
	PostgresqlDatabaseConfig *PostgresqlDatabaseConfig
	ServerConfig             *ServerConfig
	CentralAuthConfig        *CentralAuthConfig
	RedisConfig              *RedisConfig
}

func Load() (*Config, error) {
	var err error
	c := &Config{}
	c.ServerConfig = c.prepareServerConfig()
	c.PostgresqlDatabaseConfig, err = c.preparePostgresqlDatabaseConfig()
	if err != nil {
		return nil, err
	}

	c.CentralAuthConfig = c.prepareCentralAuthConfig()

	c.RedisConfig, err = c.prepareRedisConfig()
	if err != nil {
		return nil, err
	}

	if err := c.Validate(); err != nil {
		return nil, err
	}
	return c, nil
}

// SERVER CONFIGURATION
type ServerConfig struct {
	Port string
}

func (c *Config) prepareServerConfig() *ServerConfig {
	return &ServerConfig{
		Port: GetCatalogPort(),
	}
}

// POSTGRESQL CONFIGURATION
type PostgresqlDatabaseConfig struct {
	PostgresUrl string
}

func (c *Config) preparePostgresqlDatabaseConfig() (*PostgresqlDatabaseConfig, error) {
	return &PostgresqlDatabaseConfig{
		PostgresUrl: GetPostgresUrl(),
	}, nil
}

// REDIS CONFIGURATION
type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

func (c *Config) prepareRedisConfig() (*RedisConfig, error) {
	redisDB, err := strconv.Atoi(GetRedisDB())
	if err != nil {
		return nil, err
	}

	return &RedisConfig{
		Addr:     GetRedisAddr(),
		Password: GetRedisPassword(),
		DB:       redisDB,
	}, nil
}

type CentralAuthConfig struct {
	AuthorizeURL       string
	TokenURL           string
	UserInfoURL        string
	LogoutURL          string
	JWKSEndpoint       string
	JWKSRefreshSeconds int
	ClientID           string
	ClientSecret       string
	RedirectURL        string
	Scopes             []string
}

func (c *Config) prepareCentralAuthConfig() *CentralAuthConfig {
	jwksRefresh := 3600
	if v := GetJWKSRefreshInterval(); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			jwksRefresh = n
		}
	}
	return &CentralAuthConfig{
		AuthorizeURL:       GetCentralAuthorizeURL(),
		TokenURL:           GetCentralTokenURL(),
		UserInfoURL:        GetCentralUserInfoURL(),
		LogoutURL:          GetCentralLogoutURL(),
		JWKSEndpoint:       GetCentralJWKSEndpoint(),
		JWKSRefreshSeconds: jwksRefresh,
		ClientID:           GetCentralClientID(),
		ClientSecret:       GetCentralClientSecret(),
		RedirectURL:        GetCentralRedirectURL(),
		Scopes:             GetCentralScopes(),
	}
}

func (c *Config) Validate() error {
	if c.ServerConfig.Port == "" {
		return errors.New("server port is empty")
	}
	if c.PostgresqlDatabaseConfig.PostgresUrl == "" {
		return errors.New("postgresql url is empty")
	}
	// Require central SSO configuration
	if c.CentralAuthConfig == nil || c.CentralAuthConfig.ClientID == "" {
		return errors.New("central oauth client id is empty")
	}
	if c.CentralAuthConfig.ClientSecret == "" {
		return errors.New("central oauth client secret is empty")
	}
	if c.CentralAuthConfig.AuthorizeURL == "" {
		return errors.New("central oauth authorize url is empty")
	}
	if c.CentralAuthConfig.TokenURL == "" {
		return errors.New("central oauth token url is empty")
	}
	if c.RedisConfig.Addr == "" {
		return errors.New("redis addr is empty")
	}
	if c.RedisConfig.Password == "" {
		return errors.New("redis password is empty")
	}
	if c.CentralAuthConfig.JWKSEndpoint == "" {
		return errors.New("central jwks endpoint is empty")
	}
	return nil
}
