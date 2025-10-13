package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
)

var (
	watchlistMu sync.RWMutex
	watchlist   = make(map[string]*AccountInfo)
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env found; reading from environment")
	}

	nodeUrl := os.Getenv("NODE_URL")
	if nodeUrl == "" {
		log.Fatalf("NODE_URL is not set")
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	e := echo.New()
	e.GET("/watchlist", listWatchlist)
	e.PUT("/watchlist/:address", addToWatchlist)
	e.DELETE("/watchlist/:address", deleteFromWatchlist)
	e.GET("/health/live", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]any{
			"status":    "alive",
			"timestamp": time.Now().Unix(),
		})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	go func() {
		e.Logger.Fatal(e.Start(":" + port))
	}()

	go watcher(ctx)

	<-ctx.Done()
	if err := e.Shutdown(ctx); err != nil {
		e.Logger.Fatal(err)
	}
}
