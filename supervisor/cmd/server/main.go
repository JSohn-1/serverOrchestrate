package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/JSohn-1/serverOrchestrate/supervisor/api"
	"github.com/JSohn-1/serverOrchestrate/supervisor/internal/database"
	"github.com/JSohn-1/serverOrchestrate/supervisor/internal/handler"
	"github.com/JSohn-1/serverOrchestrate/supervisor/internal/security"
	"github.com/joho/godotenv"
)

func main() {
	log.Println("Server manager starting")

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	ctx := context.Background()

	db, err := database.Open(ctx, os.Getenv("DATABASE_URL"))

	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	log.Println("Connected to Postgres")

	h := handler.New(db)

	securityHandler, err := security.New(ctx, db)
	if err != nil {
		log.Fatal(err)
	}

	httpServer, err := api.NewServer(
		h,
		securityHandler,
	)

	if err != nil {
		log.Fatal(err)
	}

	log.Println("HTTP Server listening on part 8080")

	if err := http.ListenAndServe(":8080", httpServer); err != nil {
		log.Fatal(err)
	}

}
