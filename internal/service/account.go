package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"svbank.com/go-mong/internal/external"
	"svbank.com/go-mong/internal/models"
	"svbank.com/go-mong/internal/repository"
)

type AccountService struct {
	repo           repository.AccountRepository
	currencyClient external.CurrencyClient
}

func NewAccountService(repo repository.AccountRepository, currencyClient external.CurrencyClient) *AccountService {
	return &AccountService{
		repo:           repo,
		currencyClient: currencyClient,
	}
}

func (s *AccountService) CreateAccount(ctx context.Context, request *models.CreateAccountRequest) (*models.AccountResponse, error) {
	if request == nil {
		return nil, errors.New("create request cannot be nil")
	}

	if ok, err := s.currencyClient.IsValidCurrency(ctx, request.Currency); err != nil {
		return nil, fmt.Errorf("failed to validate currency: %w", err)
	} else if !ok {
		return nil, errors.New("invalid currency")
	}

	existing, _ := s.repo.GetAccountByAccountNo(ctx, request.AccountNo)
	if existing != nil {
		return nil, errors.New("account with number already exists")
	}

	account := &models.Account{
		ID:          primitive.NewObjectID(),
		AccountNo:   request.AccountNo,
		HolderName:  request.HolderName,
		AccountType: request.AccountType,
		Email:       request.Email,
		Balance:     request.Balance,
		Currency:    request.Currency,
		Status:      "active",
		CreatedAt:   time.Now().UTC(),
	}

	err := s.repo.CreateAccount(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("failed to create account: %w", err)
	}

	return mapAccountToResponse(account), nil
}

func (s *AccountService) GetAccount(ctx context.Context, accountId string) (*models.AccountResponse, error) {
	objectId, err := primitive.ObjectIDFromHex(accountId)
	if err != nil {
		return nil, fmt.Errorf("invalid account id: %w", err)
	}

	account, err := s.repo.GetAccountByID(ctx, objectId)
	if err != nil {
		return nil, fmt.Errorf("failed to get account: %w", err)
	}

	return mapAccountToResponse(account), nil
}

func (s *AccountService) GetAllAccounts(ctx context.Context) ([]models.AccountResponse, error) {

	accounts, err := s.repo.GetAllAccounts(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get all accounts: %w", err)
	}

	response := make([]models.AccountResponse, len(accounts))
	for i, acc := range accounts {
		response[i] = *mapAccountToResponse(&acc)
	}

	return response, nil
}

func (s *AccountService) UpdateAccount(ctx context.Context, accountId string, request models.UpdateAccountRequest) (*models.AccountResponse, error) {
	objectId, err := primitive.ObjectIDFromHex(accountId)
	if err != nil {
		return nil, fmt.Errorf("invalid account id: %w", err)
	}

	account, err := s.repo.GetAccountByID(ctx, objectId)
	if err != nil {
		return nil, fmt.Errorf("failed to get account: %w", err)
	}

	updateMap := make(map[string]interface{})

	updateMap["updated_at"] = time.Now().UTC()
	account.UpdatedAt = time.Now().UTC()

	if request.Status != "" {
		updateMap["status"] = request.Status
		account.Status = request.Status
	}
	if request.Balance != 0 {
		account.Balance = request.Balance
		updateMap["balance"] = request.Balance
	}
	if request.Currency != "" {
		account.Currency = request.Currency
		updateMap["currency"] = request.Currency
	}
	if request.Email != "" {
		account.Email = request.Email
		updateMap["email"] = request.Email
	}
	if request.HolderName != "" {
		account.HolderName = request.HolderName
		updateMap["holder_name"] = request.HolderName
	}

	err = s.repo.UpdateAccount(ctx, objectId, updateMap)
	if err != nil {
		return nil, fmt.Errorf("failed to update account: %w", err)
	}

	return mapAccountToResponse(account), nil
}

func (s *AccountService) DeleteAccount(ctx context.Context, accountId string) error {
	objectId, err := primitive.ObjectIDFromHex(accountId)
	if err != nil {
		return fmt.Errorf("invalid account id: %w", err)
	}

	err = s.repo.DeleteAccount(ctx, objectId)
	if err != nil {
		return fmt.Errorf("failed to delete account: %w", err)
	}

	return nil
}

func mapAccountToResponse(account *models.Account) *models.AccountResponse {
	return &models.AccountResponse{
		ID:          account.ID.Hex(),
		AccountNo:   account.AccountNo,
		HolderName:  account.HolderName,
		AccountType: account.AccountType,
		Email:       account.Email,
		Balance:     account.Balance,
		Currency:    account.Currency,
		Status:      account.Status,
		CreatedAt:   account.CreatedAt,
		UpdatedAt:   account.UpdatedAt,
	}
}
