package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.uber.org/mock/gomock"
	mocks2 "svbank.com/go-mong/internal/external/mocks"
	"svbank.com/go-mong/internal/models"
	"svbank.com/go-mong/internal/repository/mocks"
	"svbank.com/go-mong/internal/service"
)

type AccountHandlerTestSuite struct {
	suite.Suite
	mockAccountRepo    *mocks.MockAccountRepository
	mockCurrencyClient *mocks2.MockCurrencyClient
	accountService     *service.AccountService
	accountHandler     *AccountHandler
	ctrl               *gomock.Controller
}

func (suite *AccountHandlerTestSuite) SetupTest() {
	suite.ctrl = gomock.NewController(suite.T())
	suite.mockAccountRepo = mocks.NewMockAccountRepository(suite.ctrl)
	suite.mockCurrencyClient = mocks2.NewMockCurrencyClient(suite.ctrl)
	suite.accountService = service.NewAccountService(suite.mockAccountRepo, suite.mockCurrencyClient)
	suite.accountHandler = NewAccountHandler(suite.accountService)
}

func (suite *AccountHandlerTestSuite) TearDownTest() {
	suite.ctrl.Finish()
}

func TestAccountHandlerTestSuite(t *testing.T) {
	suite.Run(t, new(AccountHandlerTestSuite))
}

func MockCreateAccountRequest() *models.CreateAccountRequest {
	req := &models.CreateAccountRequest{
		AccountNo:   "ACC001",
		HolderName:  "John Doe",
		AccountType: "savings",
		Email:       "john@example.com",
		Balance:     1000.0,
		Currency:    "USD",
	}
	return req
}

func NewTestRequest(method, url string, body interface{}) (*http.Request, error) {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	return http.NewRequest(method, url, bytes.NewReader(jsonBody))
}

func NewTestContext(req *http.Request, params gin.Params) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request = req
	ctx.Params = params
	return ctx, w
}

func GetResponseBody(w *httptest.ResponseRecorder, v interface{}) {
	err := json.Unmarshal(w.Body.Bytes(), v)
	if err != nil {
		panic(fmt.Sprintf("failed to unmarshal response body: %v", err))
	}
}

func (suite *AccountHandlerTestSuite) TestCreateAccount_Success() {
	//arrange
	request := MockCreateAccountRequest()
	suite.mockCurrencyClient.EXPECT().IsValidCurrency(gomock.Any(), request.Currency).Return(true, nil)
	suite.mockAccountRepo.EXPECT().GetAccountByAccountNo(gomock.Any(), request.AccountNo).Return(nil, fmt.Errorf("account not found"))
	suite.mockAccountRepo.EXPECT().CreateAccount(gomock.Any(), gomock.Any()).Return(nil)

	httpReq, _ := NewTestRequest(http.MethodPost, "/api/v1/accounts", request)
	httpReq.Header.Set("Content-Type", "application/json")
	c, w := NewTestContext(httpReq, nil)

	//act
	suite.accountHandler.CreateAccount(c)

	//assert
	assert.Equal(suite.T(), http.StatusCreated, w.Code)

	var responseWrapper struct {
		Data models.AccountResponse `json:"data"`
	}

	GetResponseBody(w, &responseWrapper)
	assert.Equal(suite.T(), request.AccountNo, responseWrapper.Data.AccountNo)
	assert.Equal(suite.T(), request.HolderName, responseWrapper.Data.HolderName)
}

func (suite *AccountHandlerTestSuite) TestCreateAccount_ValidationFailure() {
	//arrange
	request := &models.CreateAccountRequest{}
	httpReq, _ := NewTestRequest(http.MethodPost, "/api/v1/accounts", request)
	httpReq.Header.Set("Content-Type", "application/json")
	c, w := NewTestContext(httpReq, nil)

	//act
	suite.accountHandler.CreateAccount(c)

	//assert
	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
	var responseWrapper struct {
		Error string `json:"error"`
	}
	GetResponseBody(w, &responseWrapper)
	assert.Contains(suite.T(), responseWrapper.Error, "Field validation")
}

func (suite *AccountHandlerTestSuite) TestCreateAccount_AccountAlreadyExists() {
	//arrange
	request := MockCreateAccountRequest()
	existingAccount := &models.Account{
		AccountNo: "ACC001",
		ID:        primitive.NewObjectID(),
	}
	suite.mockCurrencyClient.EXPECT().IsValidCurrency(gomock.Any(), request.Currency).Return(true, nil)
	suite.mockAccountRepo.EXPECT().GetAccountByAccountNo(gomock.Any(), request.AccountNo).Return(existingAccount, nil)
	httpReq, _ := NewTestRequest(http.MethodPost, "/api/v1/accounts", request)
	c, w := NewTestContext(httpReq, nil)

	//act
	suite.accountHandler.CreateAccount(c)

	//assert
	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
	var responseWrapper struct {
		Error string `json:"error"`
	}
	GetResponseBody(w, &responseWrapper)
	assert.Equal(suite.T(), "account with number already exists", responseWrapper.Error)
}

func (suite *AccountHandlerTestSuite) TestGetAccount_Success() {
	//arrange
	account := models.Account{
		AccountNo: "ACC001",
		ID:        primitive.NewObjectID(),
	}
	suite.mockAccountRepo.EXPECT().GetAccountByID(gomock.Any(), account.ID).Return(&account, nil)
	url := fmt.Sprintf("/api/v1/accounts/%s", account.ID.Hex())
	httpReq, _ := NewTestRequest(http.MethodGet, url, nil)
	c, w := NewTestContext(httpReq, gin.Params{{Key: "id", Value: account.ID.Hex()}})

	//act
	suite.accountHandler.GetAccount(c)

	//assert
	assert.Equal(suite.T(), http.StatusOK, w.Code)
	var response struct {
		Data models.AccountResponse `json:"data"`
	}
	GetResponseBody(w, &response)
	assert.Equal(suite.T(), account.AccountNo, response.Data.AccountNo)
}

func (suite *AccountHandlerTestSuite) TestGetAccount_Failure() {
	//arrange
	accountId := primitive.NewObjectID()
	suite.mockAccountRepo.EXPECT().GetAccountByID(gomock.Any(), accountId).Return(nil, fmt.Errorf("db error"))
	url := fmt.Sprintf("/api/v1/accounts/%s", accountId.Hex())
	httpReq, _ := NewTestRequest(http.MethodGet, url, nil)
	c, w := NewTestContext(httpReq, gin.Params{{Key: "id", Value: accountId.Hex()}})

	//act
	suite.accountHandler.GetAccount(c)

	//assert
	assert.Equal(suite.T(), http.StatusNotFound, w.Code)
	var response struct {
		Error string `json:"error"`
	}
	GetResponseBody(w, &response)
	assert.Equal(suite.T(), "failed to get account: db error", response.Error)
}

func (suite *AccountHandlerTestSuite) TestGetAllAccounts_Success() {
	//arrange
	accounts := []models.Account{
		{
			AccountNo: "ACC001",
			ID:        primitive.NewObjectID(),
		},
		{
			AccountNo: "ACC002",
			ID:        primitive.NewObjectID(),
		},
	}
	suite.mockAccountRepo.EXPECT().GetAllAccounts(gomock.Any()).Return(accounts, nil)
	httpReq, _ := NewTestRequest(http.MethodGet, "/api/v1/accounts", nil)
	c, w := NewTestContext(httpReq, nil)

	//act
	suite.accountHandler.GetAllAccounts(c)

	//assert
	assert.Equal(suite.T(), http.StatusOK, w.Code)
	var response struct {
		Data []models.AccountResponse `json:"data"`
	}

	GetResponseBody(w, &response)
	assert.Equal(suite.T(), 2, len(response.Data))
}

func (suite *AccountHandlerTestSuite) TestGetAllAccounts_Failure() {
	//arrange
	suite.mockAccountRepo.EXPECT().GetAllAccounts(gomock.Any()).Return(nil, fmt.Errorf("db error"))
	httpReq, _ := NewTestRequest(http.MethodGet, "/api/v1/accounts", nil)
	c, w := NewTestContext(httpReq, nil)

	//act
	suite.accountHandler.GetAllAccounts(c)

	//assert
	assert.Equal(suite.T(), http.StatusInternalServerError, w.Code)
	var response struct {
		Error string `json:"error"`
	}
	GetResponseBody(w, &response)
	assert.Equal(suite.T(), "failed to get all accounts: db error", response.Error)
}

func (suite *AccountHandlerTestSuite) TestUpdateAccount_Success() {
	//arrange
	request := models.UpdateAccountRequest{
		HolderName: "Jane Doe",
	}

	existingAccount := &models.Account{
		AccountNo:  "ACC001",
		ID:         primitive.NewObjectID(),
		HolderName: "John Doe",
	}

	suite.mockAccountRepo.EXPECT().GetAccountByID(gomock.Any(), existingAccount.ID).Return(existingAccount, nil)
	suite.mockAccountRepo.EXPECT().UpdateAccount(gomock.Any(), existingAccount.ID, gomock.Any()).Return(nil)

	accountId := existingAccount.ID.Hex()
	url := fmt.Sprintf("/api/v1/accounts/%s", accountId)
	httpReq, _ := NewTestRequest(http.MethodPatch, url, request)
	c, w := NewTestContext(httpReq, gin.Params{{Key: "id", Value: accountId}})

	//act
	suite.accountHandler.UpdateAccount(c)

	//assert
	assert.Equal(suite.T(), http.StatusOK, w.Code)
	var response struct {
		Data models.AccountResponse `json:"data"`
	}
	GetResponseBody(w, &response)
	assert.Equal(suite.T(), request.HolderName, response.Data.HolderName)
}

func (suite *AccountHandlerTestSuite) TestUpdateAccount_ValidationFailure() {
	//arrange
	request := models.UpdateAccountRequest{
		Email: "Jane Doe",
	}

	accountId := primitive.NewObjectID().Hex()
	url := fmt.Sprintf("/api/v1/accounts/%s", accountId)
	httpReq, _ := NewTestRequest(http.MethodPatch, url, request)
	c, w := NewTestContext(httpReq, gin.Params{{Key: "id", Value: accountId}})

	//act
	suite.accountHandler.UpdateAccount(c)

	//assert
	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)

	var response struct {
		Error string `json:"error"`
	}

	GetResponseBody(w, &response)
	assert.Contains(suite.T(), response.Error, "Field validation")
}

func (suite *AccountHandlerTestSuite) TestUpdateAccount_InternalServerError() {
	//arrange
	request := models.UpdateAccountRequest{
		HolderName: "Jane Doe",
	}

	existingAccount := &models.Account{
		AccountNo:  "ACC001",
		ID:         primitive.NewObjectID(),
		HolderName: "John Doe",
	}

	suite.mockAccountRepo.EXPECT().GetAccountByID(gomock.Any(), existingAccount.ID).Return(existingAccount, nil)
	suite.mockAccountRepo.EXPECT().UpdateAccount(gomock.Any(), existingAccount.ID, gomock.Any()).Return(fmt.Errorf("db error"))

	accountId := existingAccount.ID.Hex()
	url := fmt.Sprintf("/api/v1/accounts/%s", accountId)
	httpReq, _ := NewTestRequest(http.MethodPatch, url, request)
	c, w := NewTestContext(httpReq, gin.Params{{Key: "id", Value: accountId}})

	//act
	suite.accountHandler.UpdateAccount(c)

	//assert
	assert.Equal(suite.T(), http.StatusInternalServerError, w.Code)

	var response struct {
		Error interface{} `json:"error"`
	}

	GetResponseBody(w, &response)
	assert.Equal(suite.T(), "failed to update account: db error", response.Error)
}

func (suite *AccountHandlerTestSuite) TestDeleteAccount_Success() {
	//arrange
	accountId := primitive.NewObjectID()
	suite.mockAccountRepo.EXPECT().DeleteAccount(gomock.Any(), accountId).Return(nil)
	url := fmt.Sprintf("/api/v1/accounts/%s", accountId.Hex())
	httpReq, _ := NewTestRequest(http.MethodDelete, url, nil)
	c, w := NewTestContext(httpReq, gin.Params{{Key: "id", Value: accountId.Hex()}})

	//act
	suite.accountHandler.DeleteAccount(c)

	//assert
	assert.Equal(suite.T(), http.StatusNoContent, w.Code)
}

func (suite *AccountHandlerTestSuite) TestDeleteAccount_Failure() {
	//arrange
	accountId := primitive.NewObjectID()
	suite.mockAccountRepo.EXPECT().DeleteAccount(gomock.Any(), accountId).Return(fmt.Errorf("db error"))
	url := fmt.Sprintf("/api/v1/accounts/%s", accountId.Hex())
	httpReq, _ := NewTestRequest(http.MethodDelete, url, nil)
	c, w := NewTestContext(httpReq, gin.Params{{Key: "id", Value: accountId.Hex()}})

	//act
	suite.accountHandler.DeleteAccount(c)

	//assert
	assert.Equal(suite.T(), http.StatusInternalServerError, w.Code)
	var response struct {
		Error string `json:"error"`
	}
	GetResponseBody(w, &response)
	assert.Equal(suite.T(), "failed to delete account: db error", response.Error)
}
