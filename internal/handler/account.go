package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"svbank.com/go-mong/internal/models"
	"svbank.com/go-mong/internal/service"
)

type AccountHandler struct {
	service *service.AccountService
}

func NewAccountHandler(service *service.AccountService) *AccountHandler {
	return &AccountHandler{service: service}
}

func (h *AccountHandler) CreateAccount(ctx *gin.Context) {
	var request models.CreateAccountRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.CreateAccount(ctx, &request)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{"data": resp})
}

func (h *AccountHandler) GetAccount(ctx *gin.Context) {
	id := ctx.Param("id")

	resp, err := h.service.GetAccount(ctx, id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *AccountHandler) GetAllAccounts(ctx *gin.Context) {
	resp, err := h.service.GetAllAccounts(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *AccountHandler) UpdateAccount(ctx *gin.Context) {
	id := ctx.Param("id")

	var request models.UpdateAccountRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.UpdateAccount(ctx, id, request)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *AccountHandler) DeleteAccount(ctx *gin.Context) {
	id := ctx.Param("id")
	err := h.service.DeleteAccount(ctx, id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusNoContent, nil)
}
