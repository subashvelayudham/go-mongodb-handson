package router

import (
	"github.com/gin-gonic/gin"
	"svbank.com/go-mong/internal/config"
	"svbank.com/go-mong/internal/database"
	"svbank.com/go-mong/internal/external"
	"svbank.com/go-mong/internal/handler"
	"svbank.com/go-mong/internal/repository"
	"svbank.com/go-mong/internal/service"
)

func AddRoutes(router *gin.Engine, dbClient *database.MongoClient, cfg *config.Config) {
	api := router.Group(`/api/v1`)
	RegisterAccountRoutes(api, dbClient, cfg)
}

func RegisterAccountRoutes(api *gin.RouterGroup, dbClient *database.MongoClient, cfg *config.Config) {
	accountRepo := repository.NewAccountRepository(dbClient.GetCollection(cfg.MongoAccountCollection))
	currencyClient := external.NewHTTPCurrencyClient(cfg.CurrencyApiBaseUrl)
	accountService := service.NewAccountService(accountRepo, currencyClient)
	accountHandler := handler.NewAccountHandler(accountService)

	api.POST("/accounts", accountHandler.CreateAccount)
	api.GET("/accounts", accountHandler.GetAllAccounts)
	api.GET("/accounts/:id", accountHandler.GetAccount)
	api.PATCH("/accounts/:id", accountHandler.UpdateAccount)
	api.DELETE("/accounts/:id", accountHandler.DeleteAccount)
}
