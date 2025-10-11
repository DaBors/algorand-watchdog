package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Global HTTP client with connection pooling for efficiency
var httpClient = &http.Client{
	Transport: &http.Transport{
		MaxIdleConns:        100,              // Maximum number of idle connections
		MaxIdleConnsPerHost: 10,               // Maximum idle connections per host
		IdleConnTimeout:     90 * time.Second, // How long idle connections are kept
		DisableKeepAlives:   false,            // Enable HTTP keep-alive
	},
	Timeout: 30 * time.Second, // Request timeout
}

type AccountResponse struct {
	AccountInfo AccountInfo `json:"account"`
}

type AccountInfo struct {
	Amount          uint32 `json:"amount"`
	SpendableAmount uint32 `json:"amount-without-pending-rewards"`
}

func getAccountInformation(ctx context.Context, address string) (AccountInfo, error) {
	accountBytes, err := getRequestWithRetry(ctx, fmt.Sprintf("/v2/accounts/%s", address))
	if err != nil {
		return AccountInfo{}, err
	}

	accountPayload := AccountResponse{}
	err = json.NewDecoder(bytes.NewBuffer(accountBytes)).Decode(&accountPayload)
	if err != nil {
		return AccountInfo{}, err
	}

	return accountPayload.AccountInfo, nil
}

func getRequestWithRetry(ctx context.Context, path string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	const maxRetries = 5
	backoff := 200 * time.Millisecond
	maxBackoff := 5 * time.Second

	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt != 0 {
			sleep := backoff * (1 << attempt)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(min(sleep, maxBackoff)):
			}
		}

		req, err := http.NewRequestWithContext(ctx, "GET", os.Getenv("NODE_URL")+path, nil)
		if err != nil {
			lastErr = err
			continue
		}

		resp, err := httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		respBodyBytes, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}

		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("rpc: Non 200 status code: %d", resp.StatusCode)
			continue
		}

		return respBodyBytes, nil
	}

	if lastErr == nil {
		lastErr = errors.New("rpc: request failed after retries")
	}
	return nil, lastErr
}
