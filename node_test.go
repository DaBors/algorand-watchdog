package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGetAccountInformation_Decode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"account": map[string]any{
				"amount":                         42,
				"amount-without-pending-rewards": 40,
			},
		})
	}))
	defer server.Close()

	t.Setenv("NODE_URL", server.URL)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	info, err := getAccountInformation(ctx, "ADDR")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if info.Amount != 42 || info.SpendableAmount != 40 {
		t.Fatalf("unexpected values: %+v", info)
	}
}
