//go:build integration
// +build integration

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"svbank.com/go-mong/internal/database"
	"svbank.com/go-mong/internal/models"
)

func setupTestRepo(t *testing.T) (AccountRepository, context.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	t.Cleanup(cancel)

	dbClient, err := database.NewMongoClient(ctx, "mongodb://localhost:27017", "svbank_test")
	assert.NoError(t, err)

	collection := dbClient.GetCollection("accounts")
	t.Cleanup(func() {
		collection.Drop(ctx)
	})

	repo := NewAccountRepository(collection)
	return repo, ctx
}

func mockAccount() *models.Account {
	account := &models.Account{
		ID:          primitive.NewObjectID(),
		AccountNo:   "ACC001",
		HolderName:  "john",
		AccountType: "savings",
		Email:       "john@example.com",
		Balance:     10000,
		Currency:    "USD",
		Status:      "active",
	}
	return account
}

func TestAccountRepository_CreateAccount(t *testing.T) {
	repo, ctx := setupTestRepo(t)

	account := mockAccount()

	er := repo.CreateAccount(ctx, account)
	assert.NoError(t, er)

	result, err := repo.GetAccountByID(ctx, account.ID)
	assert.NoError(t, err)
	assert.Equal(t, account.AccountNo, result.AccountNo)
}

func TestAccountRepository_GetAccountByID(t *testing.T) {
	repo, ctx := setupTestRepo(t)

	account := mockAccount()
	err := repo.CreateAccount(ctx, account)
	assert.NoError(t, err)

	result, err := repo.GetAccountByID(ctx, account.ID)
	assert.NoError(t, err)

	assert.Equal(t, account.AccountNo, result.AccountNo)
}

func TestAccountRepository_GetAllAccounts(t *testing.T) {
	repo, ctx := setupTestRepo(t)

	accounts := []*models.Account{mockAccount()}
	for _, account := range accounts {
		err := repo.CreateAccount(ctx, account)
		assert.NoError(t, err)
	}

	result, err := repo.GetAllAccounts(ctx)
	assert.NoError(t, err)
	assert.Len(t, accounts, len(result))
}

func TestAccountRepository_GetAccountByAccountNo(t *testing.T) {
	repo, ctx := setupTestRepo(t)

	account := mockAccount()
	err := repo.CreateAccount(ctx, account)
	assert.NoError(t, err)

	result, err := repo.GetAccountByAccountNo(ctx, account.AccountNo)
	assert.NoError(t, err)
	assert.Equal(t, account.AccountNo, result.AccountNo)
}

func TestAccountRepository_UpdateAccount(t *testing.T) {
	repo, ctx := setupTestRepo(t)
	account := mockAccount()
	err := repo.CreateAccount(ctx, account)
	assert.NoError(t, err)

	updateMap := map[string]interface{}{
		"holder_name": "jane",
	}
	err = repo.UpdateAccount(ctx, account.ID, updateMap)
	assert.NoError(t, err)

	result, err := repo.GetAccountByID(ctx, account.ID)
	assert.NoError(t, err)
	assert.Equal(t, updateMap["holder_name"], result.HolderName)
}

func TestAccountRepository_DeleteAccount(t *testing.T) {
	repo, ctx := setupTestRepo(t)
	account := mockAccount()
	err := repo.CreateAccount(ctx, account)
	assert.NoError(t, err)

	err = repo.DeleteAccount(ctx, account.ID)
	assert.NoError(t, err)

	_, err = repo.GetAccountByID(ctx, account.ID)
	assert.Error(t, err)
}
