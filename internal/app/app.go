package app

import (
	"log"
	"path/filepath"

	"real-time-forum/internal/config"
	"real-time-forum/internal/database"
	HTTPServer "real-time-forum/internal/transport/http"
)

func RunApp() {
	cfgPath := filepath.Join("configs", "config.json")

	cfg, err := config.LoadConfig(cfgPath)
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.ConnectionToDB(cfg.DBPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	err = database.RunMigrations(db)
	if err != nil {
		log.Fatal(err)
	}

	HTTPServer.StartServer(cfg, db)
}
