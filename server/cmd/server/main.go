package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/itsyaboikris/DeadDrop/expiry"
	"github.com/itsyaboikris/DeadDrop/handler"
	"github.com/itsyaboikris/DeadDrop/storage"
	"github.com/spf13/viper"
)

func main() {
	cfg := loadConfig()

	// Log level from env (e.g. DEBUG, INFO, WARN, ERROR)
	level := slog.LevelInfo
	if v := viper.GetString("log_level"); v != "" {
		switch v {
		case "DEBUG", "debug":
			level = slog.LevelDebug
		case "WARN", "warn":
			level = slog.LevelWarn
		case "ERROR", "error":
			level = slog.LevelError
		}
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})))

	store, err := storage.NewSQLiteFSStore(cfg.dbPath, cfg.storagePath, cfg.expiryTTL)
	if err != nil {
		slog.Error("failed to open store", "err", err)
		os.Exit(1)
	}
	defer store.Close()
	slog.Info("store opened", "db", cfg.dbPath)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go expiry.Run(ctx, store, cfg.expiryInterval, cfg.expiryTTL)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler(store))
	mux.HandleFunc("/upload", handler.Upload(store, cfg.maxUploadBytes))
	mux.HandleFunc("/d/", handler.Download(store))

	server := &http.Server{
		Addr:              ":" + cfg.port,
		Handler:           handler.CORS(cfg.corsOrigin, mux),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		slog.Info("listening", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("shutting down")
	cancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("server shutdown", "err", err)
	}
	slog.Info("stopped")
}

func healthHandler(store *storage.SQLiteFSStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := store.Ping(ctx); err != nil {
			slog.Warn("health check failed", "err", err)
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

type config struct {
	port            string
	storagePath     string
	dbPath          string
	maxUploadBytes  int64
	expiryInterval  time.Duration
	expiryTTL       time.Duration
	corsOrigin      string
}

func loadConfig() config {
	viper.SetDefault("port", "8080")
	viper.SetDefault("storage_path", "./data")
	viper.SetDefault("db_path", "./data/deaddrop.db")
	viper.SetDefault("max_upload_mb", 10)
	viper.SetDefault("expiry_hours", 24)
	viper.SetDefault("expiry_interval_min", 15)
	viper.SetDefault("cors_origin", "*")
	viper.AutomaticEnv()

	maxMB := viper.GetInt("max_upload_mb")
	if maxMB <= 0 {
		maxMB = 10
	}
	expiryHours := viper.GetInt("expiry_hours")
	if expiryHours <= 0 {
		expiryHours = 24
	}
	expiryIntervalMin := viper.GetInt("expiry_interval_min")
	if expiryIntervalMin <= 0 {
		expiryIntervalMin = 15
	}

	dbPath := viper.GetString("db_path")
	if dbPath == "" {
		dbPath = "./data/deaddrop.db"
	}
	return config{
		port:            viper.GetString("port"),
		storagePath:     viper.GetString("storage_path"),
		dbPath:          dbPath,
		maxUploadBytes:  int64(maxMB) << 20,
		expiryInterval:  time.Duration(expiryIntervalMin) * time.Minute,
		expiryTTL:       time.Duration(expiryHours) * time.Hour,
		corsOrigin:      viper.GetString("cors_origin"),
	}
}
