package main

import (
	"context"
	"log"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/algorand/go-algorand-sdk/types"
	"github.com/labstack/echo/v4"
)

type WatchlistItem struct {
	Address         string `json:"address"`
	Amount          string `json:"amount"`
	SpendableAmount string `json:"spendableAmount"`
	Pending         bool   `json:"pending"`
}

type GetWatchlistResponse struct {
	Error   *string         `json:"error"`
	Message *string         `json:"message"`
	Results []WatchlistItem `json:"results"`
}

type Response struct {
	Error   *string `json:"error"`
	Message *string `json:"message"`
}

func addToWatchlist(c echo.Context) error {
	address := c.Param("address")

	_, err := types.DecodeAddress(address)
	if err != nil {
		msg := err.Error()
		return c.JSON(http.StatusBadRequest, Response{Error: &msg})
	}

	watchlistMu.Lock()
	defer watchlistMu.Unlock()
	if _, ok := watchlist[address]; ok {
		msg := "Address already in watchlist"
		return c.JSON(http.StatusOK, Response{Error: nil, Message: &msg})
	}

	watchlist[address] = nil

	// offloading the initial info fetching to a routine so we don't hold the network call
	go func(addr string) {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if info, err := getAccountInformation(ctx, addr); err == nil {
			watchlistMu.Lock()
			watchlist[addr] = &info
			watchlistMu.Unlock()
		} else {
			log.Printf("Initial fetch of account information for address %s failed: %v", addr, err)
		}
	}(address)

	msg := "Successfully created"
	return c.JSON(http.StatusCreated, Response{Error: nil, Message: &msg})
}

func listWatchlist(c echo.Context) error {
	watchlistMu.RLock()
	snapshot := make(map[string]*AccountInfo, len(watchlist))
	for addr, info := range watchlist {
		snapshot[addr] = info
	}
	watchlistMu.RUnlock()

	addresses := make([]string, 0, len(snapshot))
	for addr := range snapshot {
		addresses = append(addresses, addr)
	}
	sort.Strings(addresses)

	items := make([]WatchlistItem, 0, len(addresses))
	for _, addr := range addresses {
		info := snapshot[addr]
		amount := "0"
		spendable := "0"
		pending := true
		if info != nil {
			amount = strconv.FormatUint(info.Amount, 10)
			spendable = strconv.FormatUint(info.SpendableAmount, 10)
			pending = false
		}
		items = append(items, WatchlistItem{
			Address:         addr,
			Amount:          amount,
			SpendableAmount: spendable,
			Pending:         pending,
		})
	}

	msg := "Successful request"
	return c.JSON(http.StatusOK, GetWatchlistResponse{
		Error:   nil,
		Message: &msg,
		Results: items,
	})
}

func deleteFromWatchlist(c echo.Context) error {
	address := c.Param("address")

	_, err := types.DecodeAddress(address)
	if err != nil {
		msg := err.Error()
		return c.JSON(http.StatusBadRequest, Response{Error: &msg})
	}

	watchlistMu.Lock()
	defer watchlistMu.Unlock()
	if _, ok := watchlist[address]; ok {
		delete(watchlist, address)
		msg := "Successful request"
		return c.JSON(http.StatusOK, Response{Error: nil, Message: &msg})
	}

	msg := "Address not found in watchlist"
	return c.JSON(http.StatusNotFound, Response{Error: &msg})
}
