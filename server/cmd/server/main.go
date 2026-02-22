package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/itsyaboikris/DeadDrop/expiry"
	"github.com/itsyaboikris/DeadDrop/handler"
	"github.com/itsyaboikris/DeadDrop/storage"
	"github.com/spf13/viper"
)

func main() {
	cfg := loadConfig()

	store, err := storage.NewFSStore(cfg.storagePath)
	if err != nil {
		log.Fatal(err)
	}

	go expiry.Run(context.Background(), store, cfg.expiryInterval, cfg.expiryTTL)

	mux := http.NewServeMux()
	mux.HandleFunc("/upload", handler.Upload(store, cfg.maxUploadBytes))
	mux.HandleFunc("/d/", handler.Download(store))

	addr := ":" + cfg.port
	fmt.Println("Listening on", addr)
	log.Fatal(http.ListenAndServe(addr, handler.CORS(cfg.corsOrigin, mux)))
}

type config struct {
	port            string
	storagePath     string
	maxUploadBytes  int64
	expiryInterval  time.Duration
	expiryTTL       time.Duration
	corsOrigin      string
}

func loadConfig() config {
	viper.SetDefault("port", "8080")
	viper.SetDefault("storage_path", "./data")
	viper.SetDefault("max_upload_mb", 10)
	viper.SetDefault("expiry_hours", 24)
	viper.SetDefault("expiry_interval_min", 15)
	viper.SetDefault("cors_origin", "*")
	viper.AutomaticEnv() // PORT, STORAGE_PATH, etc. override defaults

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

	return config{
		port:            viper.GetString("port"),
		storagePath:     viper.GetString("storage_path"),
		maxUploadBytes:  int64(maxMB) << 20,
		expiryInterval:  time.Duration(expiryIntervalMin) * time.Minute,
		expiryTTL:       time.Duration(expiryHours) * time.Hour,
		corsOrigin:      viper.GetString("cors_origin"),
	}
}
