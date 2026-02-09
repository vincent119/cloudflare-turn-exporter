package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"

	"github.com/vincent119/cloudflare-turn-exporter/internal/collectors/turn"
	"github.com/vincent119/cloudflare-turn-exporter/internal/config"
	"github.com/vincent119/cloudflare-turn-exporter/internal/infra/cloudflare"
	"github.com/vincent119/cloudflare-turn-exporter/internal/infra/logger"
)

var (
	Version = "dev"
)

func main() {
	// 1. Load Configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("failed to load config: %v\n", err)
		os.Exit(1)
	}

	// 2. Initialize Logger
	log, err := logger.New(cfg.Log)
	if err != nil {
		fmt.Printf("failed to init logger: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = log.Sync() }()

	log.Info("starting cloudflare-turn-exporter", zap.String("version", Version))

	// 3. Initialize Cloudflare Client
	if cfg.CF.APIToken == "" || cfg.CF.AccountID == "" {
		log.Fatal("missing cloudflare credentials (API Token or Account ID)")
	}
	cfClient := cloudflare.NewClient(cfg.CF.APIToken, cfg.CF.AccountID)

	// 4. Register Collectors
	reg := prometheus.NewRegistry()
	turnCollector := turn.NewCollector(cfClient, log, cfg.CF.AccountID)

	if err := reg.Register(turnCollector); err != nil {
		log.Fatal("failed to register turn collector", zap.Error(err))
	}

	// Add standard Go process metrics
	reg.MustRegister(prometheus.NewProcessCollector(prometheus.ProcessCollectorOpts{}))
	reg.MustRegister(prometheus.NewGoCollector())

	// 5. Setup HTTP Server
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

	// 6. Start Server in Goroutine
	go func() {
		log.Info("server listening", zap.Int("port", cfg.Exporter.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("server failed to start", zap.Error(err))
		}
	}()

	// 7. Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("server forced to shutdown", zap.Error(err))
	}

	log.Info("server exited")
}
