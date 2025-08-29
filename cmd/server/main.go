package main

import (
	"log"

	"github.com/M-ballabio1/go_rest_biomed_tracking/internal/api"
	"github.com/M-ballabio1/go_rest_biomed_tracking/internal/storage"
)

func main() {
	if err := storage.InitDB("biomed_animals.db"); err != nil {
		log.Fatal("DB init failed:", err)
	}

	r := api.SetupRouter()
	r.Run(":8080")
}