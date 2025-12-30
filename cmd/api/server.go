package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"svbank.com/go-mong/internal/database"
)

type Server struct {
	srv *http.Server
}

func NewServer(address string, router *gin.Engine) *Server {
	return &Server{
		srv: &http.Server{
			Addr:    address,
			Handler: router,
		},
	}
}

func (s *Server) Start() {
	go func() {
		log.Println("Starting server on port ", s.srv.Addr)
		if err := s.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("failed to start server: %v", err)
		}
	}()
}

func (s *Server) Shutdown(ctx context.Context, dbClient *database.MongoClient) {
	<-ctx.Done()
	log.Println("Gracefully shutting down server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer shutdownCancel()

	//shutdown http server
	if err := s.srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	//close database connection
	if err := dbClient.Close(shutdownCtx); err != nil {
		log.Printf("Error disconnecting from MongoDB: %v", err)
	} else {
		log.Println("Database connection closed")
	}

	log.Println("server stopped")
}
