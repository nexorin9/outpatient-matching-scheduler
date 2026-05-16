package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config holds all configuration for the application
type Config struct {
	Database  DatabaseConfig  `mapstructure:"database"`
	Server    ServerConfig    `mapstructure:"server"`
	Matcher   MatcherConfig   `mapstructure:"matcher"`
	Fairness  FairnessConfig  `mapstructure:"fairness"`
	WebSocket WebSocketConfig `mapstructure:"websocket"`
	Logging   LoggingConfig   `mapstructure:"logging"`
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Path           string `mapstructure:"path"`
	MaxOpenConns   int    `mapstructure:"max_open_conns"`
	MaxIdleConns   int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetime int   `mapstructure:"conn_max_lifetime"`
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	ReadTimeout  int    `mapstructure:"read_timeout"`
	WriteTimeout int    `mapstructure:"write_timeout"`
}

// MatcherConfig holds matcher/CLI configuration
type MatcherConfig struct {
	LogLevel string `mapstructure:"log_level"`
	LogFile  string `mapstructure:"log_file"`
}

// FairnessConfig holds fairness algorithm configuration
type FairnessConfig struct {
	MinWaitTimeMinutes  int `mapstructure:"min_wait_time_minutes"`
	MaxWaitTimeMinutes  int `mapstructure:"max_wait_time_minutes"`
	DefaultCapacityPerHour int `mapstructure:"default_capacity_per_hour"`
}

// WebSocketConfig holds WebSocket configuration
type WebSocketConfig struct {
	PingInterval int `mapstructure:"ping_interval"`
	PongTimeout  int `mapstructure:"pong_timeout"`
}

// LoggingConfig holds logging configuration
type LoggingConfig struct {
	Level    string      `mapstructure:"level"`
	Format   string      `mapstructure:"format"`
	Rotation RotationConfig `mapstructure:"rotation"`
}

// RotationConfig holds log rotation configuration
type RotationConfig struct {
	MaxSize  int `mapstructure:"max_size"`
	MaxFiles int `mapstructure:"max_files"`
}

// GetConnMaxLifetime returns the connection max lifetime as a Duration
func (d *DatabaseConfig) GetConnMaxLifetime() time.Duration {
	return time.Duration(d.ConnMaxLifetime) * time.Second
}

// GetPingInterval returns the ping interval as a Duration
func (w *WebSocketConfig) GetPingInterval() time.Duration {
	return time.Duration(w.PingInterval) * time.Second
}

// GetPongTimeout returns the pong timeout as a Duration
func (w *WebSocketConfig) GetPongTimeout() time.Duration {
	return time.Duration(w.PongTimeout) * time.Second
}

// GetServerAddress returns the server address in host:port format
func (s *ServerConfig) GetServerAddress() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

var cfg *Config

// Load reads configuration from file and environment variables
func Load(configPath string) (*Config, error) {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	// Set defaults
	viper.SetDefault("database.path", "./data/clinic.db")
	viper.SetDefault("database.max_open_conns", 25)
	viper.SetDefault("database.max_idle_conns", 5)
	viper.SetDefault("database.conn_max_lifetime", 300)
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.port", 3001)
	viper.SetDefault("server.read_timeout", 30)
	viper.SetDefault("server.write_timeout", 30)
	viper.SetDefault("matcher.log_level", "info")
	viper.SetDefault("matcher.log_file", "./logs/matcher.log")
	viper.SetDefault("fairness.min_wait_time_minutes", 0)
	viper.SetDefault("fairness.max_wait_time_minutes", 120)
	viper.SetDefault("fairness.default_capacity_per_hour", 10)
	viper.SetDefault("websocket.ping_interval", 30)
	viper.SetDefault("websocket.pong_timeout", 10)
	viper.SetDefault("logging.level", "info")
	viper.SetDefault("logging.format", "json")
	viper.SetDefault("logging.rotation.max_size", 20)
	viper.SetDefault("logging.rotation.max_files", 14)

	// Enable environment variable override
	viper.AutomaticEnv()

	// Read the configuration file
	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Unmarshal into Config struct
	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	cfg = &config
	return &config, nil
}

// Get returns the loaded configuration
func Get() *Config {
	return cfg
}