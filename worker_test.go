package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestWatcherUpdatesState(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"account": map[string]any{
				"amount":                         10,
				"amount-without-pending-rewards": 9,
			},
		})
	}))
	defer server.Close()

	t.Setenv("NODE_URL", server.URL)
	t.Setenv("WATCH_INTERVAL_SECONDS", "1")

	watchlistMu.Lock()
	watchlist = map[string]*AccountInfo{"ADDR": nil}
	watchlistMu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go watcher(ctx)

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		watchlistMu.RLock()
		v := watchlist["ADDR"]
		watchlistMu.RUnlock()
		if v != nil && v.Amount == 10 && v.SpendableAmount == 9 {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("watcher did not update state in time")
}
