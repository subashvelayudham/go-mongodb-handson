package repository

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"svbank.com/go-mong/internal/models"
)

//go:generate mockgen -destination=mocks/mock_account.go -package=mocks . AccountRepository
type AccountRepository interface {
	CreateAccount(ctx context.Context, account *models.Account) error
	GetAccountByID(ctx context.Context, accountId primitive.ObjectID) (*models.Account, error)
	GetAccountByAccountNo(ctx context.Context, accountNo string) (*models.Account, error)
	GetAllAccounts(ctx context.Context) ([]models.Account, error)
	UpdateAccount(ctx context.Context, accountId primitive.ObjectID, updateMap map[string]interface{}) error
	DeleteAccount(ctx context.Context, accountId primitive.ObjectID) error
}

type accountRepository struct {
	collection *mongo.Collection
}

func NewAccountRepository(collection *mongo.Collection) AccountRepository {
	return &accountRepository{
		collection: collection,
	}
}

func (r *accountRepository) CreateAccount(ctx context.Context, account *models.Account) error {
	_, err := r.collection.InsertOne(ctx, account)

	return err
}

func (r *accountRepository) GetAccountByAccountNo(ctx context.Context, accountNo string) (*models.Account, error) {
	account := &models.Account{}
	err := r.collection.FindOne(ctx, bson.M{"account_no": accountNo}).Decode(account)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, fmt.Errorf("account not found with account no %s", accountNo)
		}
		return nil, err
	}
	return account, nil
}

func (r *accountRepository) GetAccountByID(ctx context.Context, accountId primitive.ObjectID) (*models.Account, error) {
	account := &models.Account{}
	err := r.collection.FindOne(ctx, bson.M{"_id": accountId}).Decode(account)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, fmt.Errorf("account not found with id %s", accountId)
		}
		return nil, err
	}
	return account, nil
}

func (r *accountRepository) GetAllAccounts(ctx context.Context) ([]models.Account, error) {
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}

	var accounts []models.Account
	if err := cursor.All(ctx, &accounts); err != nil {
		return nil, err
	}
	return accounts, nil
}

func (r *accountRepository) UpdateAccount(ctx context.Context, accountId primitive.ObjectID, updateMap map[string]interface{}) error {
	_, err := r.collection.UpdateOne(ctx, bson.M{"_id": accountId}, bson.M{"$set": updateMap})
	return err
}

func (r *accountRepository) DeleteAccount(ctx context.Context, accountId primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": accountId})
	return err
}
