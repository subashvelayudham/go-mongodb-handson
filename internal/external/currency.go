package external

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

//go:generate mockgen -destination=mocks/mock_curreny.go -package=mocks . CurrencyClient
type CurrencyClient interface {
	IsValidCurrency(ctx context.Context, currency string) (bool, error)
}

type HTTPCurrencyClient struct {
	baseURL string
	client  *http.Client
}

func NewHTTPCurrencyClient(baseURL string) *HTTPCurrencyClient {
	return &HTTPCurrencyClient{baseURL: baseURL, client: &http.Client{
		Timeout: 5 * time.Second,
	}}
}

func (c *HTTPCurrencyClient) IsValidCurrency(ctx context.Context, currency string) (bool, error) {
	req, _ := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.baseURL+"/currencies.json",
		nil,
	)

	resp, err := c.client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	var data map[string]string

	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return false, err
	}

	_, ok := data[strings.ToUpper(currency)]
	return ok, nil
}
