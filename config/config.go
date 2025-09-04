package config

import (
	"fmt"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
	"go.uber.org/fx"
	"strings"
)

type Config struct {
	Port   int    `mapstructure:"PORT"`
	DbUrl  string `mapstructure:"DB_URL"`
	AppEnv string `mapstructure:"APP_ENV"`
}

func (c *Config) Addr() string {
	return fmt.Sprintf(":%d", c.Port)
}

func (c *Config) Validate() error {
	if c.DbUrl == "" {
		return fmt.Errorf("DB_URL is required")
	}
	if c.Port <= 0 || c.Port > 65535 {
		return fmt.Errorf("invalid port: %d", c.Port)
	}
	return nil
}

func NewConfig() (*Config, error) {
	_ = godotenv.Load(".env")
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")
	_ = v.ReadInConfig()

	v.SetDefault("PORT", 8040)
	v.SetDefault("APP_ENV", "development")

	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	_ = v.BindEnv("PORT")
	_ = v.BindEnv("APP_ENV")
	_ = v.BindEnv("DB_URL")

	cfg := &Config{
		Port:   v.GetInt("PORT"),
		DbUrl:  v.GetString("DB_URL"),
		AppEnv: v.GetString("APP_ENV"),
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("failed to validate config: %w", err)
	}

	return cfg, nil
}

func Provide() fx.Option {
	return fx.Provide(NewConfig)
}
