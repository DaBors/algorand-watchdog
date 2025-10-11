package main

import (
	"net/http"

	"github.com/algorand/go-algorand-sdk/types"
	"github.com/labstack/echo/v4"
)

type AddAddressReq struct {
	Address string `json:"address"`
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

	watchlist[address] = AccountInfo{}

	msg := "Successfully created"
	return c.JSON(http.StatusCreated, Response{Error: nil, Message: &msg})
}
