package client

import (
	"bytes"
	"context"
	productclient "ecommerce-product-client"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type ProductClientHTTP struct {
	BaseURL    string
	HTTPClient *http.Client
}

func NewProductClientHTTP(baseURL string, timeout time.Duration) productclient.ProductClient {
	return &ProductClientHTTP{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *ProductClientHTTP) GetProduct(ctx context.Context, id string) (*productclient.ProductDTO, error) {
	url := fmt.Sprintf("%s/api/products/%s", c.BaseURL, id)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("network error on get product: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("product not found with id: %s", id)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("product service returned status: %d", resp.StatusCode)
	}

	var dto productclient.ProductDTO
	if err := json.NewDecoder(resp.Body).Decode(&dto); err != nil {
		return nil, fmt.Errorf("failed to decode product response: %w", err)
	}

	return &dto, nil
}

type ReduceStockRequest struct {
	Quantity int `json:"quantity"`
}

func (c *ProductClientHTTP) ReduceStock(ctx context.Context, id string, qty int) error {
	url := fmt.Sprintf("%s/api/products/%s/reduce-stock", c.BaseURL, id)

	payload := ReduceStockRequest{Quantity: qty}
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("network error on reduce stock: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("failed to reduce stock, product service returned status: %d", resp.StatusCode)
	}

	return nil
}