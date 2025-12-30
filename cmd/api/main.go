package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"svbank.com/go-mong/internal/config"
	"svbank.com/go-mong/internal/database"
	"svbank.com/go-mong/internal/router"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg := config.LoadConfig()

	dbClient, _ := SetupDatabase(ctx, cfg)

	r := gin.Default()
	router.AddRoutes(r, dbClient, cfg)

	serverAddr := ":" + cfg.ApiPort
	server := NewServer(serverAddr, r)
	server.Start()
	server.Shutdown(ctx, dbClient)
}

func SetupDatabase(ctx context.Context, cfg *config.Config) (*database.MongoClient, error) {

	client, err := database.NewMongoClient(ctx, cfg.MongoURI, cfg.MongoDatabase)

	if err != nil {
		log.Fatalf("failed to connect to MongoDB: %v\n", err)
	}

	err = client.Ping(ctx)
	if err != nil {
		log.Fatalf("failed to ping MongoDB: %v", err)
	}

	fmt.Println("Connected to MongoDB")
	return client, nil
}
