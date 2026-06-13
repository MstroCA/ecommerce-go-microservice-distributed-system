package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	App      AppConfig
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	Kafka    KafkaConfig
	Log      LogConfig
	Telemetry TelemetryConfig
}

type AppConfig   struct{ Env, Version, Name string }
type ServerConfig struct {
	Host         string
	Port         int
	Mode         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}
type DatabaseConfig struct {
	Host, User, Password, DBName, SSLMode string
	Port                                  int
	MaxConns, MinConns                    int32
}
type RedisConfig struct {
	Host, Password string
	Port, DB       int
}
type KafkaConfig struct {
	Brokers []string
	GroupID string
}
type LogConfig struct{ Level, Format string }
type TelemetryConfig struct{ Endpoint, ServiceName string }

func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s pool_max_conns=%d pool_min_conns=%d",
		d.Host, d.Port, d.User, d.Password, d.DBName, d.SSLMode, d.MaxConns, d.MinConns,
	)
}
func (d DatabaseConfig) MigrationURL() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		d.User, d.Password, d.Host, d.Port, d.DBName, d.SSLMode)
}
func (r RedisConfig) Addr() string { return fmt.Sprintf("%s:%d", r.Host, r.Port) }

func Load() (*Config, error) {
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	_ = viper.ReadInConfig()

	viper.SetDefault("APP_ENV", "development")
	viper.SetDefault("APP_VERSION", "1.0.0")
	viper.SetDefault("SERVER_HOST", "0.0.0.0")
	viper.SetDefault("SERVER_PORT", 8082)
	viper.SetDefault("GIN_MODE", "debug")
	viper.SetDefault("SERVER_READ_TIMEOUT", "15s")
	viper.SetDefault("SERVER_WRITE_TIMEOUT", "15s")
	viper.SetDefault("SERVER_IDLE_TIMEOUT", "60s")
	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", 5432)
	viper.SetDefault("DB_USER", "ecommerce")
	viper.SetDefault("DB_PASSWORD", "ecommerce_secret")
	viper.SetDefault("DB_NAME", "product_db")
	viper.SetDefault("DB_SSLMODE", "disable")
	viper.SetDefault("DB_MAX_CONNS", 25)
	viper.SetDefault("DB_MIN_CONNS", 5)
	viper.SetDefault("REDIS_HOST", "localhost")
	viper.SetDefault("REDIS_PORT", 6379)
	viper.SetDefault("REDIS_DB", 0)
	viper.SetDefault("KAFKA_BROKERS", "localhost:9092")
	viper.SetDefault("KAFKA_GROUP_ID", "product-service-group")
	viper.SetDefault("OTEL_ENDPOINT", "localhost:4317")
	viper.SetDefault("OTEL_SERVICE_NAME", "product-service")
	viper.SetDefault("LOG_LEVEL", "debug")
	viper.SetDefault("LOG_FORMAT", "json")

	return &Config{
		App: AppConfig{
			Env: viper.GetString("APP_ENV"), Version: viper.GetString("APP_VERSION"), Name: "product-service",
		},
		Server: ServerConfig{
			Host:         viper.GetString("SERVER_HOST"),
			Port:         viper.GetInt("SERVER_PORT"),
			Mode:         viper.GetString("GIN_MODE"),
			ReadTimeout:  viper.GetDuration("SERVER_READ_TIMEOUT"),
			WriteTimeout: viper.GetDuration("SERVER_WRITE_TIMEOUT"),
			IdleTimeout:  viper.GetDuration("SERVER_IDLE_TIMEOUT"),
		},
		Database: DatabaseConfig{
			Host: viper.GetString("DB_HOST"), Port: viper.GetInt("DB_PORT"),
			User: viper.GetString("DB_USER"), Password: viper.GetString("DB_PASSWORD"),
			DBName: viper.GetString("DB_NAME"), SSLMode: viper.GetString("DB_SSLMODE"),
			MaxConns: int32(viper.GetInt("DB_MAX_CONNS")), MinConns: int32(viper.GetInt("DB_MIN_CONNS")),
		},
		Redis: RedisConfig{
			Host: viper.GetString("REDIS_HOST"), Port: viper.GetInt("REDIS_PORT"),
			Password: viper.GetString("REDIS_PASSWORD"), DB: viper.GetInt("REDIS_DB"),
		},
		Kafka: KafkaConfig{
			Brokers: viper.GetStringSlice("KAFKA_BROKERS"), GroupID: viper.GetString("KAFKA_GROUP_ID"),
		},
		Log: LogConfig{
			Level: viper.GetString("LOG_LEVEL"), Format: viper.GetString("LOG_FORMAT"),
		},
		Telemetry: TelemetryConfig{
			Endpoint: viper.GetString("OTEL_ENDPOINT"), ServiceName: viper.GetString("OTEL_SERVICE_NAME"),
		},
	}, nil
}
