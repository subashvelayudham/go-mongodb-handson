package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.uber.org/mock/gomock"
	mocks2 "svbank.com/go-mong/internal/external/mocks"
	"svbank.com/go-mong/internal/models"
	"svbank.com/go-mong/internal/repository/mocks"
)

type AccountServiceTestSuite struct {
	suite.Suite
	mockAccountRepo    *mocks.MockAccountRepository
	mockCurrencyClient *mocks2.MockCurrencyClient
	accountService     *AccountService
	ctrl               *gomock.Controller
}

func (suite *AccountServiceTestSuite) SetupTest() {
	suite.ctrl = gomock.NewController(suite.T())
	suite.mockAccountRepo = mocks.NewMockAccountRepository(suite.ctrl)
	suite.mockCurrencyClient = mocks2.NewMockCurrencyClient(suite.ctrl)
	suite.accountService = NewAccountService(suite.mockAccountRepo, suite.mockCurrencyClient)
}

func (suite *AccountServiceTestSuite) TearDownTest() {
	suite.ctrl.Finish()
}

func TestAccountServiceTestSuite(t *testing.T) {
	suite.Run(t, new(AccountServiceTestSuite))
}

func (suite *AccountServiceTestSuite) TestCreateAccount_Success() {
	req := MockCreateAccountRequest()

	suite.mockCurrencyClient.EXPECT().IsValidCurrency(gomock.Any(), req.Currency).Return(true, nil)
	suite.mockAccountRepo.EXPECT().GetAccountByAccountNo(gomock.Any(), req.AccountNo).Return(nil, fmt.Errorf("account with number already exists"))

	suite.mockAccountRepo.EXPECT().CreateAccount(gomock.Any(), gomock.Any()).Return(nil)

	resp, err := suite.accountService.CreateAccount(context.Background(), req)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), resp)
	assert.Equal(suite.T(), req.AccountNo, resp.AccountNo)
}

func (suite *AccountServiceTestSuite) TestCreateAccount_NilRequest() {
	resp, err := suite.accountService.CreateAccount(context.Background(), nil)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), resp)
	assert.Equal(suite.T(), "create request cannot be nil", err.Error())
}

func (suite *AccountServiceTestSuite) TestCreateAccount_AccountAlreadyExists() {
	req := MockCreateAccountRequest()

	existingAccount := models.Account{
		AccountNo: "ACC001",
		ID:        primitive.NewObjectID(),
	}
	suite.mockCurrencyClient.EXPECT().IsValidCurrency(gomock.Any(), req.Currency).Return(true, nil)
	suite.mockAccountRepo.EXPECT().GetAccountByAccountNo(gomock.Any(), req.AccountNo).Return(&existingAccount, nil)

	resp, err := suite.accountService.CreateAccount(context.Background(), req)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), resp)
	assert.Equal(suite.T(), "account with number already exists", err.Error())
}

func MockCreateAccountRequest() *models.CreateAccountRequest {
	req := &models.CreateAccountRequest{
		AccountNo:  "ACC001",
		HolderName: "John Doe",
		Email:      "john@example.com",
		Balance:    1000.0,
		Currency:   "USD",
	}
	return req
}

func (suite *AccountServiceTestSuite) TestCreateAccount_DBFailure() {
	req := MockCreateAccountRequest()
	suite.mockCurrencyClient.EXPECT().IsValidCurrency(gomock.Any(), req.Currency).Return(true, nil)
	suite.mockAccountRepo.EXPECT().GetAccountByAccountNo(gomock.Any(), req.AccountNo).Return(nil, nil)
	suite.mockAccountRepo.EXPECT().CreateAccount(gomock.Any(), gomock.Any()).Return(fmt.Errorf("db error"))

	resp, err := suite.accountService.CreateAccount(context.Background(), req)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), resp)
	assert.Equal(suite.T(), "failed to create account: db error", err.Error())
}

func (suite *AccountServiceTestSuite) TestCreateAccount_CurrencyValidationFailure() {
	req := MockCreateAccountRequest()
	suite.mockCurrencyClient.EXPECT().IsValidCurrency(gomock.Any(), req.Currency).Return(false, nil)

	resp, err := suite.accountService.CreateAccount(context.Background(), req)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), resp)
	assert.Equal(suite.T(), "invalid currency", err.Error())
}

func (suite *AccountServiceTestSuite) TestGetAccount_Success() {
	accountId := "6952809e79be46d74a902223"
	objectId, _ := primitive.ObjectIDFromHex(accountId)

	existingAccount := &models.Account{
		AccountNo: "ACC001",
		ID:        objectId,
	}
	suite.mockAccountRepo.EXPECT().GetAccountByID(gomock.Any(), objectId).Return(existingAccount, nil)

	resp, err := suite.accountService.GetAccount(context.Background(), accountId)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), resp)
	assert.Equal(suite.T(), existingAccount.AccountNo, resp.AccountNo)
}

func (suite *AccountServiceTestSuite) TestGetAccount_InvalidAccountId() {
	accountId := "6952809e79be46d74a902223zzz"

	resp, err := suite.accountService.GetAccount(context.Background(), accountId)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), resp)
	assert.Equal(suite.T(), "invalid account id: the provided hex string is not a valid ObjectID", err.Error())
}

func (suite *AccountServiceTestSuite) TestGetAccount_Failure() {
	accountId := "6952809e79be46d74a902223"
	objectId, _ := primitive.ObjectIDFromHex(accountId)

	suite.mockAccountRepo.EXPECT().GetAccountByID(gomock.Any(), objectId).Return(nil, fmt.Errorf("db error"))
	resp, err := suite.accountService.GetAccount(context.Background(), accountId)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), resp)
	assert.Equal(suite.T(), "failed to get account: db error", err.Error())
}

func (suite *AccountServiceTestSuite) TestGetAllAccounts_Success() {
	var accounts []models.Account
	account1 := models.Account{
		AccountNo: "ACC001",
		ID:        primitive.NewObjectID(),
	}
	accounts = append(accounts, account1)
	account2 := models.Account{
		AccountNo: "ACC002",
		ID:        primitive.NewObjectID(),
	}
	accounts = append(accounts, account2)

	suite.mockAccountRepo.EXPECT().GetAllAccounts(gomock.Any()).Return(accounts, nil)

	resp, err := suite.accountService.GetAllAccounts(context.Background())
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), resp)
	assert.Equal(suite.T(), 2, len(resp))
}

func (suite *AccountServiceTestSuite) TestGetAllAccounts_Failure() {
	suite.mockAccountRepo.EXPECT().GetAllAccounts(gomock.Any()).Return(nil, fmt.Errorf("db error"))

	resp, err := suite.accountService.GetAllAccounts(context.Background())
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), resp)
	assert.Equal(suite.T(), "failed to get all accounts: db error", err.Error())
}

func getUpdateAccountRequest() models.UpdateAccountRequest {
	request := models.UpdateAccountRequest{
		HolderName: "John",
		Email:      "john@gmail.cop",
		Balance:    111000.0,
		Currency:   "USD",
		Status:     "active",
	}

	return request
}

func (suite *AccountServiceTestSuite) TestUpdateAccount_Success() {
	request := getUpdateAccountRequest()
	accountId := "6952809e79be46d74a902223"
	objectId, _ := primitive.ObjectIDFromHex(accountId)

	account := &models.Account{
		ID:         objectId,
		AccountNo:  "ACC001",
		HolderName: "John Doe",
		Balance:    1000.0,
		Email:      "john@example.com",
		UpdatedAt:  time.Now(),
		Status:     "active",
	}

	suite.mockAccountRepo.EXPECT().GetAccountByID(gomock.Any(), objectId).Return(account, nil)
	suite.mockAccountRepo.EXPECT().UpdateAccount(gomock.Any(), objectId, gomock.Any()).Return(nil)

	resp, err := suite.accountService.UpdateAccount(context.Background(), accountId, request)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), resp)
	assert.Equal(suite.T(), request.HolderName, resp.HolderName)
}

func (suite *AccountServiceTestSuite) TestUpdateAccount_Failure() {
	request := getUpdateAccountRequest()
	accountId := "6952809e79be46d74a902223"
	objectId, _ := primitive.ObjectIDFromHex(accountId)

	account := &models.Account{
		ID:         objectId,
		AccountNo:  "ACC001",
		HolderName: "John Doe",
		Balance:    1000.0,
		Email:      "john@example.com",
		UpdatedAt:  time.Now(),
		Status:     "active",
	}

	suite.mockAccountRepo.EXPECT().GetAccountByID(gomock.Any(), objectId).Return(account, nil)
	suite.mockAccountRepo.EXPECT().UpdateAccount(gomock.Any(), objectId, gomock.Any()).Return(fmt.Errorf("db error"))

	resp, err := suite.accountService.UpdateAccount(context.Background(), accountId, request)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), resp)
	assert.Equal(suite.T(), "failed to update account: db error", err.Error())
}

func (suite *AccountServiceTestSuite) TestUpdateAccount_WhenAccountNotFound_Failure() {
	request := getUpdateAccountRequest()
	accountId := "6952809e79be46d74a902223"
	objectId, _ := primitive.ObjectIDFromHex(accountId)

	suite.mockAccountRepo.EXPECT().GetAccountByID(gomock.Any(), objectId).Return(nil, fmt.Errorf("resource not found"))

	resp, err := suite.accountService.UpdateAccount(context.Background(), accountId, request)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), resp)
	assert.Equal(suite.T(), "failed to get account: resource not found", err.Error())
}

func (suite *AccountServiceTestSuite) TestUpdateAccount_WhenAccountIdIsInvalid_Failure() {
	accountId := "6952809e79be46d74a902223zz"

	_, err := suite.accountService.UpdateAccount(context.Background(), accountId, getUpdateAccountRequest())
	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), "invalid account id: the provided hex string is not a valid ObjectID", err.Error())
}

func (suite *AccountServiceTestSuite) TestDeleteAccount_Success() {
	accountId := "6952809e79be46d74a902223"
	objectId, _ := primitive.ObjectIDFromHex(accountId)

	suite.mockAccountRepo.EXPECT().DeleteAccount(gomock.Any(), objectId).Return(nil)

	err := suite.accountService.DeleteAccount(context.Background(), accountId)
	assert.NoError(suite.T(), err)
}

func (suite *AccountServiceTestSuite) TestDeleteAccount_Failure() {
	accountId := "6952809e79be46d74a902223"
	objectId, _ := primitive.ObjectIDFromHex(accountId)

	suite.mockAccountRepo.EXPECT().DeleteAccount(gomock.Any(), objectId).Return(fmt.Errorf("db error"))

	err := suite.accountService.DeleteAccount(context.Background(), accountId)
	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), "failed to delete account: db error", err.Error())
}

func (suite *AccountServiceTestSuite) TestDeleteAccount_WhenAccountIdIsInvalid_Failure() {
	accountId := "6952809e79be46d74a902223zz"

	err := suite.accountService.DeleteAccount(context.Background(), accountId)
	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), "invalid account id: the provided hex string is not a valid ObjectID", err.Error())
}
