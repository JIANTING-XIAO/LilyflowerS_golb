package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
}

type ServerConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"`
}

func (s ServerConfig) Address() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

type DatabaseConfig struct {
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	User         string `yaml:"user"`
	Password     string `yaml:"password"`
	Name         string `yaml:"name"`
	Charset      string `yaml:"charset"`
	ParseTime    bool   `yaml:"parseTime"`
	Loc          string `yaml:"loc"`
	MaxIdleConns int    `yaml:"maxIdleConns"`
	MaxOpenConns int    `yaml:"maxOpenConns"`
	AutoMigrate  bool   `yaml:"autoMigrate"`
}

func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=%t&loc=%s",
		d.User,
		d.Password,
		d.Host,
		d.Port,
		d.Name,
		d.Charset,
		d.ParseTime,
		d.Loc,
	)
}

func Load() (*Config, error) {
	cfg := defaultConfig()

	configPath, err := resolveConfigPath()
	if err != nil {
		return nil, err
	}

	content, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("read config file %s: %w", configPath, err)
	}

	if err := yaml.Unmarshal(content, cfg); err != nil {
		return nil, fmt.Errorf("parse config file %s: %w", configPath, err)
	}

	applyEnvOverrides(cfg)

	return cfg, nil
}

func resolveConfigPath() (string, error) {
	if customPath := os.Getenv("LILY_CONFIG_PATH"); customPath != "" {
		return customPath, nil
	}

	candidates := []string{
		filepath.Join("config", "app.yaml"),
		filepath.Join("lily_back", "config", "app.yaml"),
	}

	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	}

	return "", fmt.Errorf(
		"config file not found; tried: %s",
		candidates,
	)
}

func defaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Host: "0.0.0.0",
			Port: 8080,
			Mode: "debug",
		},
		Database: DatabaseConfig{
			Host:         "127.0.0.1",
			Port:         3306,
			User:         "root",
			Password:     "",
			Name:         "lily_blog",
			Charset:      "utf8mb4",
			ParseTime:    true,
			Loc:          "Local",
			MaxIdleConns: 5,
			MaxOpenConns: 20,
			AutoMigrate:  true,
		},
	}
}

func applyEnvOverrides(cfg *Config) {
	cfg.Server.Host = getEnv("LILY_SERVER_HOST", cfg.Server.Host)
	cfg.Server.Port = getEnvAsInt("LILY_SERVER_PORT", cfg.Server.Port)
	cfg.Server.Mode = getEnv("LILY_GIN_MODE", cfg.Server.Mode)

	cfg.Database.Host = getEnv("LILY_DB_HOST", cfg.Database.Host)
	cfg.Database.Port = getEnvAsInt("LILY_DB_PORT", cfg.Database.Port)
	cfg.Database.User = getEnv("LILY_DB_USER", cfg.Database.User)
	cfg.Database.Password = getEnv("LILY_DB_PASSWORD", cfg.Database.Password)
	cfg.Database.Name = getEnv("LILY_DB_NAME", cfg.Database.Name)
	cfg.Database.Charset = getEnv("LILY_DB_CHARSET", cfg.Database.Charset)
	cfg.Database.ParseTime = getEnvAsBool("LILY_DB_PARSE_TIME", cfg.Database.ParseTime)
	cfg.Database.Loc = getEnv("LILY_DB_LOC", cfg.Database.Loc)
	cfg.Database.MaxIdleConns = getEnvAsInt("LILY_DB_MAX_IDLE_CONNS", cfg.Database.MaxIdleConns)
	cfg.Database.MaxOpenConns = getEnvAsInt("LILY_DB_MAX_OPEN_CONNS", cfg.Database.MaxOpenConns)
	cfg.Database.AutoMigrate = getEnvAsBool("LILY_DB_AUTO_MIGRATE", cfg.Database.AutoMigrate)
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	value := getEnv(key, "")
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvAsBool(key string, fallback bool) bool {
	value := getEnv(key, "")
	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}
