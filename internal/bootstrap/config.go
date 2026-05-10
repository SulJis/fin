package bootstrap

import (
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	Env      string         `env:"ENV" envDefault:"development"`
	Logging  LoggingConfig  `                                   envPrefix:"LOGGING_"`
	HTTP     HTTPConfig     `                                   envPrefix:"HTTP_"`
	Swagger  SwaggerConfig  `                                   envPrefix:"SWAGGER_"`
	Postgres PostgresConfig `                                   envPrefix:"POSTGRES_"`
}

type LoggingConfig struct {
	Level string `env:"LEVEL" envDefault:"debug"`
}

type HTTPConfig struct {
	Port           int           `env:"PORT"             envDefault:"8080"`
	ReadTimeout    time.Duration `env:"READ_TIMEOUT"     envDefault:"10s"`
	WriteTimeout   time.Duration `env:"WRITE_TIMEOUT"    envDefault:"10s"`
	MaxHeaderBytes int           `env:"MAX_HEADER_BYTES" envDefault:"1048576"`
}

type SwaggerConfig struct {
	Host     string `env:"HOST"`
	BasePath string `env:"BASE_PATH" envDefault:"/v1"`
	Schemes  string `env:"SCHEMES" envDefault:"http"`
}

type PostgresConfig struct {
	Host            string        `env:"HOST"              envDefault:"localhost"`
	Port            int           `env:"PORT"              envDefault:"5432"`
	User            string        `env:"USER"              envDefault:"postgres"`
	Password        string        `env:"PASSWORD"          envDefault:"postgres"`
	Database        string        `env:"DATABASE"          envDefault:"fin"`
	SSLMode         string        `env:"SSL_MODE"          envDefault:"disable"`
	ConnectTimeout  time.Duration `env:"CONNECT_TIMEOUT"   envDefault:"5s"`
	MaxOpenConns    int           `env:"MAX_OPEN_CONNS"    envDefault:"25"`
	MaxIdleConns    int           `env:"MAX_IDLE_CONNS"    envDefault:"25"`
	ConnMaxLifetime time.Duration `env:"CONN_MAX_LIFETIME" envDefault:"30m"`
}

func LoadConfig() (Config, error) {
	// Load .env if present; silently ignored when the file does not exist
	// so production environments can rely purely on real env vars.
	_ = godotenv.Load()
	return loadConfig(env.Options{})
}

func loadConfig(options env.Options) (Config, error) {
	var cfg Config
	if err := env.ParseWithOptions(&cfg, options); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}

	cfg.Env = strings.ToLower(strings.TrimSpace(cfg.Env))
	cfg.Logging.Level = strings.ToLower(strings.TrimSpace(cfg.Logging.Level))
	cfg.Postgres.SSLMode = strings.ToLower(strings.TrimSpace(cfg.Postgres.SSLMode))
	cfg.Swagger.Host = strings.TrimSpace(cfg.Swagger.Host)
	cfg.Swagger.BasePath = strings.TrimSpace(cfg.Swagger.BasePath)
	cfg.Swagger.Schemes = strings.ToLower(strings.TrimSpace(cfg.Swagger.Schemes))

	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("validate config: %w", err)
	}

	return cfg, nil
}

func (c Config) Validate() error {
	var errs []error

	switch c.Env {
	case "development", "test", "production":
	default:
		errs = append(errs, fmt.Errorf("ENV must be one of development, test, production"))
	}

	var logLevel slog.Level
	if err := logLevel.UnmarshalText([]byte(c.Logging.Level)); err != nil {
		errs = append(errs, fmt.Errorf("LOGGING_LEVEL is invalid"))
	}

	if c.HTTP.Port < 1 || c.HTTP.Port > 65535 {
		errs = append(errs, fmt.Errorf("HTTP_PORT must be between 1 and 65535"))
	}
	if c.HTTP.ReadTimeout <= 0 {
		errs = append(errs, fmt.Errorf("HTTP_READ_TIMEOUT must be greater than 0"))
	}
	if c.HTTP.WriteTimeout <= 0 {
		errs = append(errs, fmt.Errorf("HTTP_WRITE_TIMEOUT must be greater than 0"))
	}
	if c.HTTP.MaxHeaderBytes <= 0 {
		errs = append(errs, fmt.Errorf("HTTP_MAX_HEADER_BYTES must be greater than 0"))
	}

	if c.Swagger.BasePath == "" || !strings.HasPrefix(c.Swagger.BasePath, "/") {
		errs = append(errs, fmt.Errorf("SWAGGER_BASE_PATH must start with /"))
	}

	for _, scheme := range strings.Split(c.Swagger.Schemes, ",") {
		normalizedScheme := strings.TrimSpace(strings.ToLower(scheme))
		switch normalizedScheme {
		case "http", "https":
		default:
			errs = append(errs, fmt.Errorf("SWAGGER_SCHEMES must contain only http or https"))
		}
	}

	if strings.TrimSpace(c.Postgres.Host) == "" {
		errs = append(errs, fmt.Errorf("POSTGRES_HOST is required"))
	}
	if c.Postgres.Port < 1 || c.Postgres.Port > 65535 {
		errs = append(errs, fmt.Errorf("POSTGRES_PORT must be between 1 and 65535"))
	}
	if strings.TrimSpace(c.Postgres.User) == "" {
		errs = append(errs, fmt.Errorf("POSTGRES_USER is required"))
	}
	if strings.TrimSpace(c.Postgres.Database) == "" {
		errs = append(errs, fmt.Errorf("POSTGRES_DATABASE is required"))
	}
	if c.Postgres.ConnectTimeout <= 0 {
		errs = append(errs, fmt.Errorf("POSTGRES_CONNECT_TIMEOUT must be greater than 0"))
	}
	if c.Postgres.MaxOpenConns <= 0 {
		errs = append(errs, fmt.Errorf("POSTGRES_MAX_OPEN_CONNS must be greater than 0"))
	}
	if c.Postgres.MaxIdleConns < 0 {
		errs = append(errs, fmt.Errorf("POSTGRES_MAX_IDLE_CONNS must be 0 or greater"))
	}
	if c.Postgres.MaxIdleConns > c.Postgres.MaxOpenConns {
		errs = append(
			errs,
			fmt.Errorf("POSTGRES_MAX_IDLE_CONNS cannot exceed POSTGRES_MAX_OPEN_CONNS"),
		)
	}
	if c.Postgres.ConnMaxLifetime <= 0 {
		errs = append(errs, fmt.Errorf("POSTGRES_CONN_MAX_LIFETIME must be greater than 0"))
	}

	switch c.Postgres.SSLMode {
	case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
	default:
		errs = append(errs, fmt.Errorf("POSTGRES_SSL_MODE is invalid"))
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	return nil
}

func (c Config) HTTPAddr() string {
	return ":" + strconv.Itoa(c.HTTP.Port)
}

func (p PostgresConfig) DSN() string {
	query := url.Values{}
	query.Set("sslmode", p.SSLMode)
	query.Set("connect_timeout", strconv.Itoa(int(p.ConnectTimeout/time.Second)))

	return (&url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(p.User, p.Password),
		Host:     netJoinHostPort(p.Host, p.Port),
		Path:     p.Database,
		RawQuery: query.Encode(),
	}).String()
}

func netJoinHostPort(host string, port int) string {
	return host + ":" + strconv.Itoa(port)
}
