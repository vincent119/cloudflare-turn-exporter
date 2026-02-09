package logger

import (
	"github.com/vincent119/zlogger"
	"go.uber.org/zap"

	"github.com/vincent119/cloudflare-turn-exporter/internal/config"
)

// New initializes the global zlogger and returns the zap logger instance.
// Note: zlogger is designed as a singleton, so this function initializes the global state.
func New(cfg config.LogConfig) (*zap.Logger, error) {
	zCfg := &zlogger.Config{
		Level:  cfg.Level,
		Format: cfg.Format,
		// Default outputs to stdout if not specified in our config
		Outputs: []string{"console"},
	}

	zlogger.Init(zCfg)

	return zlogger.GetLogger(), nil
}
