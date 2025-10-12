package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"
)

func watchInterval() time.Duration {
	if str := os.Getenv("WATCH_INTERVAL_SECONDS"); str != "" {
		if num, err := strconv.Atoi(str); err == nil && num > 0 {
			return time.Duration(num) * time.Second
		}
	}
	return 60 * time.Second
}

func watcher(ctx context.Context) {
	ticker := time.NewTicker(watchInterval())
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("WATCHER: received shutdown signal")
			return
		case <-ticker.C:
			// create a read copy of the watchlist so we don't block the write lock on network requests
			watchlistMu.RLock()
			watchlistCopy := make(map[string]*AccountInfo, len(watchlist))
			for address, info := range watchlist {
				watchlistCopy[address] = info
			}
			watchlistMu.RUnlock()

			// iterate over the watchlist and check the balance of each account
			changes := make(map[string]AccountInfo)
			for address, currentInfo := range watchlistCopy {
				newInfo, err := getAccountInformation(ctx, address)
				if err != nil {
					log.Println(fmt.Sprintf("Couldn't fetch latest info on address: %s", address), err.Error())
					continue
				}

				if currentInfo == nil || currentInfo.Amount != newInfo.Amount || currentInfo.SpendableAmount != newInfo.SpendableAmount {
					if currentInfo != nil {
						log.Printf("WATCHER: %s amount %d->%d, spendable %d->%d",
							address, currentInfo.Amount, newInfo.Amount, currentInfo.SpendableAmount, newInfo.SpendableAmount)
					}
					changes[address] = newInfo
				}
			}

			if len(changes) == 0 {
				continue
			}

			watchlistMu.Lock()
			for address, newInfo := range changes {
				watchlist[address] = &newInfo
			}
			watchlistMu.Unlock()

		}
	}
}
