package config

import (
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config holds the global configuration
type Config struct {
	Exporter ExporterConfig `mapstructure:"exporter"`
	CF       CloudflareConfig `mapstructure:"cloudflare"`
	Log      LogConfig        `mapstructure:"log"`
}

type ExporterConfig struct {
	Port           int           `mapstructure:"port"`
	ScrapeInterval time.Duration `mapstructure:"scrape_interval"`
}

type CloudflareConfig struct {
	APIToken  string `mapstructure:"api_token"`
	AccountID string `mapstructure:"account_id"`
}

type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"` // json or console
}

func Load() (*Config, error) {
	v := viper.New()

	// Set defaults
	v.SetDefault("exporter.port", 9091)
	v.SetDefault("exporter.scrape_interval", "60s")
	v.SetDefault("log.level", "info")
	v.SetDefault("log.format", "json")

	// Environment variables
	v.SetEnvPrefix("CF_EXPORTER")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Config file
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("./configs")
	v.AddConfigPath(".")

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
