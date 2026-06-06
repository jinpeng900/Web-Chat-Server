package config

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Config struct {
	Server ServerConfig
	MySQL  MySQLConfig
	Redis  RedisConfig
	JWT    JWTConfig
}

type ServerConfig struct {
	APIAddr string
	WSAddr  string
	NodeID  string
}

type MySQLConfig struct {
	DSN                    string
	MaxOpenConns           int
	MaxIdleConns           int
	ConnMaxLifetimeSeconds int
}

type RedisConfig struct {
	Addr                string
	Password            string
	DB                  int
	KeyPrefix           string
	PoolSize            int
	MinIdleConns        int
	DialTimeoutSeconds  int
	ReadTimeoutSeconds  int
	WriteTimeoutSeconds int
	OnlineTTLSeconds    int
	DedupTTLSeconds     int
	RateLimitTTLSeconds int
}

type JWTConfig struct {
	Secret        string
	ExpireSeconds int64
}

func Load(path string) (*Config, error) {
	cfg := defaultConfig()

	configPath := path
	if configPath == "" {
		configPath = os.Getenv("CHAT_CONFIG")
	}
	if configPath == "" {
		configPath = findConfig()
	}

	if configPath != "" {
		if err := mergeYAML(configPath, cfg); err != nil {
			return nil, err
		}
	}

	if envPath := findDotEnv(); envPath != "" {
		if err := loadDotEnv(envPath); err != nil {
			return nil, err
		}
	}

	applyEnv(cfg)
	if cfg.MySQL.DSN == "" {
		return nil, errors.New("mysql dsn is empty")
	}
	if cfg.JWT.Secret == "" || cfg.JWT.Secret == "change-me" {
		// Keep development usable, but make the weak secret visible in logs through config.
		cfg.JWT.Secret = "dev-secret-change-before-production"
	}
	return cfg, nil
}

func defaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			APIAddr: "127.0.0.1:8080",
			WSAddr:  "127.0.0.1:8081",
			NodeID:  "ws-node-1",
		},
		MySQL: MySQLConfig{
			MaxOpenConns:           50,
			MaxIdleConns:           10,
			ConnMaxLifetimeSeconds: 1800,
		},
		Redis: RedisConfig{
			Addr:                "127.0.0.1:6379",
			KeyPrefix:           "chat:",
			PoolSize:            20,
			MinIdleConns:        5,
			DialTimeoutSeconds:  5,
			ReadTimeoutSeconds:  3,
			WriteTimeoutSeconds: 3,
			OnlineTTLSeconds:    60,
			DedupTTLSeconds:     86400,
			RateLimitTTLSeconds: 60,
		},
		JWT: JWTConfig{
			Secret:        "dev-secret-change-before-production",
			ExpireSeconds: 86400,
		},
	}
}

func findConfig() string {
	candidates := []string{
		filepath.Clean(filepath.Join("..", "config", "config.yaml")),
		filepath.Clean(filepath.Join("config", "config.yaml")),
		filepath.Clean(filepath.Join("..", "..", "config", "config.yaml")),
	}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return ""
}

func findDotEnv() string {
	candidates := []string{
		filepath.Clean(filepath.Join(".env")),
		filepath.Clean(filepath.Join("..", ".env")),
		filepath.Clean(filepath.Join("code", ".env")),
	}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return ""
}

func mergeYAML(path string, cfg *Config) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	section := ""
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasSuffix(line, ":") && !strings.Contains(line, " ") {
			section = strings.TrimSuffix(line, ":")
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := cleanYAMLValue(parts[1])
		setValue(cfg, section, key, value)
	}
	return scanner.Err()
}

func loadDotEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := cleanEnvValue(parts[1])
		if key == "" || os.Getenv(key) != "" {
			continue
		}
		if err := os.Setenv(key, value); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func cleanYAMLValue(value string) string {
	value = strings.TrimSpace(value)
	value = strings.Trim(value, "\"")
	return value
}

func cleanEnvValue(value string) string {
	value = strings.TrimSpace(value)
	value = strings.Trim(value, "\"")
	value = strings.Trim(value, "'")
	return value
}

func setValue(cfg *Config, section, key, value string) {
	switch section {
	case "server":
		switch key {
		case "api_addr":
			cfg.Server.APIAddr = value
		case "ws_addr":
			cfg.Server.WSAddr = value
		case "node_id":
			cfg.Server.NodeID = value
		}
	case "mysql":
		switch key {
		case "dsn":
			cfg.MySQL.DSN = value
		case "max_open_conns":
			cfg.MySQL.MaxOpenConns = atoi(value, cfg.MySQL.MaxOpenConns)
		case "max_idle_conns":
			cfg.MySQL.MaxIdleConns = atoi(value, cfg.MySQL.MaxIdleConns)
		case "conn_max_lifetime_seconds":
			cfg.MySQL.ConnMaxLifetimeSeconds = atoi(value, cfg.MySQL.ConnMaxLifetimeSeconds)
		}
	case "redis":
		switch key {
		case "addr":
			cfg.Redis.Addr = value
		case "password":
			cfg.Redis.Password = value
		case "db":
			cfg.Redis.DB = atoi(value, cfg.Redis.DB)
		case "key_prefix":
			cfg.Redis.KeyPrefix = value
		case "pool_size":
			cfg.Redis.PoolSize = atoi(value, cfg.Redis.PoolSize)
		case "min_idle_conns":
			cfg.Redis.MinIdleConns = atoi(value, cfg.Redis.MinIdleConns)
		case "dial_timeout_seconds":
			cfg.Redis.DialTimeoutSeconds = atoi(value, cfg.Redis.DialTimeoutSeconds)
		case "read_timeout_seconds":
			cfg.Redis.ReadTimeoutSeconds = atoi(value, cfg.Redis.ReadTimeoutSeconds)
		case "write_timeout_seconds":
			cfg.Redis.WriteTimeoutSeconds = atoi(value, cfg.Redis.WriteTimeoutSeconds)
		case "online_ttl_seconds":
			cfg.Redis.OnlineTTLSeconds = atoi(value, cfg.Redis.OnlineTTLSeconds)
		case "dedup_ttl_seconds":
			cfg.Redis.DedupTTLSeconds = atoi(value, cfg.Redis.DedupTTLSeconds)
		case "rate_limit_ttl_seconds":
			cfg.Redis.RateLimitTTLSeconds = atoi(value, cfg.Redis.RateLimitTTLSeconds)
		}
	case "jwt":
		switch key {
		case "secret":
			cfg.JWT.Secret = value
		case "expire_seconds":
			cfg.JWT.ExpireSeconds = int64(atoi(value, int(cfg.JWT.ExpireSeconds)))
		}
	}
}

func atoi(value string, fallback int) int {
	n, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return n
}

func applyEnv(cfg *Config) {
	if v := os.Getenv("CHAT_API_ADDR"); v != "" {
		cfg.Server.APIAddr = v
	}
	if v := os.Getenv("CHAT_MYSQL_DSN"); v != "" {
		cfg.MySQL.DSN = v
	} else if dsn := mysqlDSNFromEnv(); dsn != "" {
		cfg.MySQL.DSN = dsn
	}
	if v := os.Getenv("CHAT_REDIS_ADDR"); v != "" {
		cfg.Redis.Addr = v
	}
	if v := os.Getenv("CHAT_REDIS_PASSWORD"); v != "" {
		cfg.Redis.Password = v
	}
	if v := os.Getenv("CHAT_REDIS_DB"); v != "" {
		cfg.Redis.DB = atoi(v, cfg.Redis.DB)
	}
	if v := os.Getenv("CHAT_REDIS_KEY_PREFIX"); v != "" {
		cfg.Redis.KeyPrefix = v
	}
	if v := os.Getenv("CHAT_JWT_SECRET"); v != "" {
		cfg.JWT.Secret = v
	}
}

func mysqlDSNFromEnv() string {
	user := os.Getenv("CHAT_MYSQL_USER")
	password := os.Getenv("CHAT_MYSQL_PASSWORD")
	if user == "" && password == "" {
		return ""
	}

	host := envOrDefault("CHAT_MYSQL_HOST", "127.0.0.1")
	port := envOrDefault("CHAT_MYSQL_PORT", "3306")
	database := envOrDefault("CHAT_MYSQL_DATABASE", "chat_server")
	params := envOrDefault("CHAT_MYSQL_PARAMS", "charset=utf8mb4&parseTime=true&loc=Local")

	auth := user
	if password != "" {
		auth += ":" + password
	}
	return auth + "@tcp(" + host + ":" + port + ")/" + database + "?" + params
}

func envOrDefault(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
