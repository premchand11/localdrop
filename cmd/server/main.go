package main

import (
	"log"
	"net/http"

	"github.com/premchand11/localdrop/internal/api"
	"github.com/premchand11/localdrop/internal/config"
	"github.com/premchand11/localdrop/internal/database"
)

func main() {
	cfg := config.Load()
	db, err := database.New(cfg.DBPath)
	if err != nil {
		log.Fatal(err)
	}
	if err := database.Migrate(db); err != nil {
		log.Fatal(err)
	}
	log.Printf("serever started on :%s", cfg.Port)

	errp := http.ListenAndServe(
		":"+cfg.Port,
		api.Router(),
	)
	if errp != nil {
		log.Fatal(errp)
	}
}
