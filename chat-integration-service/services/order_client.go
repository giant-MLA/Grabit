package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type OrderClient struct {
	baseURL string
	client  *http.Client
}

type ProductSearchResponse struct {
	ProductID    string  `json:"productId"`
	SellerID     string  `json:"sellerId"`
	Name         string  `json:"name"`
	Price        float64 `json:"price"`
	CurrencyCode string  `json:"currencyCode"`
}

type CreateOrderByProductRequest struct {
	BuyerID         string `json:"buyerId"`
	ProductID       string `json:"productId"`
	Quantity        int    `json:"quantity"`
	PlatformID      string `json:"platformId"`
	ContactPhone    string `json:"contactPhone"`
	DeliveryAddress string `json:"deliveryAddress"`
}

type OrderResponse struct {
	OrderID         string  `json:"orderId"`
	BuyerID         string  `json:"buyerId"`
	SellerID        string  `json:"sellerId"`
	Amount          float64 `json:"amount"`
	Status          string  `json:"status"`
	PaymentStatus   string  `json:"paymentStatus"`
	DeliveryDetails string  `json:"deliveryDetails"`
	QrCodeData      string  `json:"qrCodeData"`
}

func NewOrderClient(baseURL string) *OrderClient {
	return &OrderClient{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (oc *OrderClient) SearchProducts(searchTerm string) ([]ProductSearchResponse, error) {
	url := fmt.Sprintf("%s/api/products/search?q=%s", oc.baseURL, searchTerm)

	resp, err := oc.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to search products: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("product search failed with status %d: %s", resp.StatusCode, string(body))
	}

	var products []ProductSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&products); err != nil {
		return nil, fmt.Errorf("failed to decode products: %w", err)
	}

	return products, nil
}

func (oc *OrderClient) CreateOrderByProduct(req CreateOrderByProductRequest) (*OrderResponse, error) {
	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/api/orders/by-product", oc.baseURL)

	httpReq, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := oc.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("order creation failed with status %d: %s", resp.StatusCode, string(body))
	}

	var orderResp OrderResponse
	if err := json.NewDecoder(resp.Body).Decode(&orderResp); err != nil {
		return nil, fmt.Errorf("failed to decode order response: %w", err)
	}

	return &orderResp, nil
}

func (oc *OrderClient) CreateOrderFromCart(req map[string]interface{}) (*OrderResponse, error) {
	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/api/orders/cart", oc.baseURL)

	httpReq, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := oc.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to create order from cart: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("cart order creation failed with status %d: %s", resp.StatusCode, string(body))
	}

	var orderResp OrderResponse
	if err := json.NewDecoder(resp.Body).Decode(&orderResp); err != nil {
		return nil, fmt.Errorf("failed to decode order response: %w", err)
	}

	return &orderResp, nil
}

func (oc *OrderClient) GetOrder(orderID string) (*OrderResponse, error) {
	url := fmt.Sprintf("%s/api/orders/%s", oc.baseURL, orderID)

	resp, err := oc.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get order failed with status %d", resp.StatusCode)
	}

	var apiResp struct {
		Data OrderResponse `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode order response: %w", err)
	}

	return &apiResp.Data, nil
}
