package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/algorand/go-algorand-sdk/crypto"
	"github.com/labstack/echo/v4"
)

func setupEcho() *echo.Echo {
	e := echo.New()

	e.GET("/watchlist", listWatchlist)
	e.PUT("/watchlist/:address", addToWatchlist)
	e.DELETE("/watchlist/:address", deleteFromWatchlist)

	return e
}

func TestPutWatchlist_InvalidAddress(t *testing.T) {
	e := setupEcho()

	request := httptest.NewRequest(http.MethodPut, "/watchlist/INVALID_ADDRESS", nil)
	recorder := httptest.NewRecorder()

	ctx := e.NewContext(request, recorder)
	ctx.SetParamNames("address")
	ctx.SetParamValues("INVALID_ADDRESS")

	if err := addToWatchlist(ctx); err != nil {
		t.Fatalf("handler error: %v", err)
	}

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recorder.Code)
	}
}

func TestPutWatchlist_CreatedAndIdempotent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"account": map[string]any{
				"amount":                         1,
				"amount-without-pending-rewards": 1,
			},
		})
	}))
	defer server.Close()

	watchlistMu.Lock()
	watchlist = make(map[string]*AccountInfo)
	watchlistMu.Unlock()

	address := crypto.GenerateAccount().Address.String()

	e := setupEcho()

	// initial put
	request1 := httptest.NewRequest(http.MethodPut, "/watchlist/"+address, nil)
	recorder1 := httptest.NewRecorder()

	ctx1 := e.NewContext(request1, recorder1)
	ctx1.SetParamNames("address")
	ctx1.SetParamValues(address)

	if err := addToWatchlist(ctx1); err != nil {
		t.Fatalf("handler error: %v", err)
	}

	if recorder1.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", recorder1.Code)
	}

	// test put is idempotent
	request2 := httptest.NewRequest(http.MethodPut, "/watchlist/"+address, nil)
	recorder2 := httptest.NewRecorder()

	ctx2 := e.NewContext(request2, recorder2)
	ctx2.SetParamNames("address")
	ctx2.SetParamValues(address)

	if err := addToWatchlist(ctx2); err != nil {
		t.Fatalf("handler error: %v", err)
	}

	if recorder2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder2.Code)
	}
}

func TestGetWatchlist_PendingAndLoaded(t *testing.T) {
	watchlistMu.Lock()
	watchlist = map[string]*AccountInfo{
		"ADDR_PENDING": nil,
		"ADDR_READY":   {Amount: 123, SpendableAmount: 100},
	}
	watchlistMu.Unlock()

	e := setupEcho()

	request := httptest.NewRequest(http.MethodGet, "/watchlist", nil)
	recorder := httptest.NewRecorder()

	ctx := e.NewContext(request, recorder)

	if err := listWatchlist(ctx); err != nil {
		t.Fatalf("handler error: %v", err)
	}

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}

	var resp GetWatchlistResponse
	if err := json.NewDecoder(strings.NewReader(recorder.Body.String())).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if len(resp.Results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(resp.Results))
	}
}

func TestDeleteWatchlist(t *testing.T) {
	e := setupEcho()

	address := crypto.GenerateAccount().Address.String()

	watchlistMu.Lock()
	watchlist = map[string]*AccountInfo{address: {Amount: 1, SpendableAmount: 1}}
	watchlistMu.Unlock()

	// standard delete -> 200
	request := httptest.NewRequest(http.MethodDelete, "/watchlist/"+address, nil)
	recorder := httptest.NewRecorder()

	ctx := e.NewContext(request, recorder)
	ctx.SetParamNames("address")
	ctx.SetParamValues(address)

	if err := deleteFromWatchlist(ctx); err != nil {
		t.Fatalf("handler error: %v", err)
	}

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}

	// already deleted/not found -> 404
	request2 := httptest.NewRequest(http.MethodDelete, "/watchlist/"+address, nil)
	record2 := httptest.NewRecorder()

	ctx2 := e.NewContext(request2, record2)
	ctx2.SetParamNames("address")
	ctx2.SetParamValues(address)

	if err := deleteFromWatchlist(ctx2); err != nil {
		t.Fatalf("handler error: %v", err)
	}

	if record2.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", record2.Code)
	}

	// invalid address -> 400
	requestInvalid := httptest.NewRequest(http.MethodDelete, "/watchlist/INVALID", nil)
	recorderInvalid := httptest.NewRecorder()

	ctxInvalid := e.NewContext(requestInvalid, recorderInvalid)
	ctxInvalid.SetParamNames("address")
	ctxInvalid.SetParamValues("INVALID")

	if err := deleteFromWatchlist(ctxInvalid); err != nil {
		t.Fatalf("handler error: %v", err)
	}

	if recorderInvalid.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recorderInvalid.Code)
	}
}
