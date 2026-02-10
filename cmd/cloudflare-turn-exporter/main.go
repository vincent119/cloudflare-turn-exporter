package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/vincent119/cloudflare-turn-exporter/internal/collectors/turn"
	"github.com/vincent119/cloudflare-turn-exporter/internal/config"
	"github.com/vincent119/cloudflare-turn-exporter/internal/infra/cloudflare"
	"github.com/vincent119/cloudflare-turn-exporter/internal/infra/logger"
	"github.com/vincent119/commons/graceful"
	"github.com/vincent119/zlogger"
)

var (
	Version = "dev"
)

func main() {
	// 1. 載入設定
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("failed to load config: %v\n", err)
		os.Exit(1)
	}

	// 2. 初始化 Logger
	log, err := logger.New(cfg.Log)
	if err != nil {
		fmt.Printf("failed to init logger: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = log.Sync() }()

	log.Info("starting cloudflare-turn-exporter", zlogger.String("version", Version))

	// 3. 初始化 Cloudflare Client
	if cfg.CF.APIToken == "" || cfg.CF.AccountID == "" {
		log.Fatal("missing cloudflare credentials (API Token or Account ID)")
	}
	cfClient := cloudflare.NewClient(cfg.CF.APIToken, cfg.CF.AccountID)

	// 4. 註冊 Collectors
	reg := prometheus.NewRegistry()
	turnCollector := turn.NewCollector(cfClient, log, cfg.CF.AccountID)

	if err := reg.Register(turnCollector); err != nil {
		log.Fatal("failed to register turn collector", zlogger.Err(err))
	}

	reg.MustRegister(collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	reg.MustRegister(collectors.NewGoCollector())

	// 5. 設定 HTTP Server
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{Registry: reg}))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Exporter.Port),
		Handler: mux,
	}

	// 6. 使用 graceful 套件管理生命週期
	// slog logger 供 graceful 套件使用
	slogLogger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := graceful.Run(
		// 主要任務：啟動 HTTP Server
		graceful.HTTPTask(srv),

		// 設定 Logger
		graceful.WithLogger(slogLogger),

		// 設定 Shutdown Timeout
		graceful.WithTimeout(10*time.Second),

		// 關機清理：停止 HTTP Server（LIFO 順序）
		graceful.WithCleanup(func(ctx context.Context) error {
			log.Info("shutting down http server...")
			return srv.Shutdown(ctx)
		}),
	); err != nil {
		log.Error("application exited with error", zlogger.Err(err))
		os.Exit(1)
	}

	log.Info("server exited")
}
