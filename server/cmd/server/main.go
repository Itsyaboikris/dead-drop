package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/itsyaboikris/DeadDrop/handler"
	"github.com/itsyaboikris/DeadDrop/storage"
)

func main() {
	store, err := storage.NewFSStore("./data")
	if err != nil {
		log.Fatal(err)
	}
	_ = store

	http.HandleFunc("/upload", handler.Upload(store))
	http.HandleFunc("/d/", handler.Download(store))

	fmt.Println("Listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
