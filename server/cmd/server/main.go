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
)

func main() {
	store, err := storage.NewFSStore("./data")
	if err != nil {
		log.Fatal(err)
	}

	// Run expiry job in background: every 15 min, delete drops older than 24h
	go expiry.Run(context.Background(), store, 15*time.Minute, 24*time.Hour)

	http.HandleFunc("/upload", handler.Upload(store))
	http.HandleFunc("/d/", handler.Download(store))

	fmt.Println("Listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
