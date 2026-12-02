package main

import (
	"log"
	"os"

	"github.com/aaravpanchalijs-code/Ghostwire-SoC-26/coordination-server/database"
	"github.com/aaravpanchalijs-code/Ghostwire-SoC-26/coordination-server/routes"
	"github.com/aaravpanchalijs-code/Ghostwire-SoC-26/coordination-server/routes/general"
)

func main() {
	clientID := os.Getenv("GOOGLE_CLIENT_ID")

	if clientID == "" {
		log.Fatal("GOOGLE_CLIENT_ID is not set")
	}
	if os.Getenv("GOOGLE_CLIENT_SECRET") == "" {
		log.Fatal("GOOGLE_CLIENT_SECRET is not set")
	}
	if err := general.InitializeOIDC(clientID); err != nil {
		log.Fatal(err)
	}

	databasePath := os.Getenv("GHOSTWIRE_DATABASE_PATH")
	if databasePath == "" {
		databasePath = "test.db"
	}
	if err := database.InitializeDatabase(databasePath); err != nil {
		log.Fatal(err)
	}
	srv := routes.CreateServer()
	log.Fatal(srv.ListenAndServe())
}
