package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"
)

type ChangeLog struct {
	Address            string `json:"address"`
	OldAmount          uint64 `json:"oldAmount"`
	NewAmount          uint64 `json:"newAmount"`
	OldSpendableAmount uint64 `json:"oldSpendableAmount"`
	NewSpendableAmount uint64 `json:"newSpendableAmount"`
	Delta              int64  `json:"delta"`
	SpendableDelta     int64  `json:"spendableDelta"`
	Timestamp          int64  `json:"ts"`
}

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
			snapshot := make(map[string]*AccountInfo, len(watchlist))
			for address, info := range watchlist {
				snapshot[address] = info
			}
			watchlistMu.RUnlock()

			// iterate over the watchlist and check the balance of each account
			changes := make(map[string]AccountInfo)
			for address, currentInfo := range snapshot {
				newInfo, err := getAccountInformation(ctx, address)
				if err != nil {
					log.Println(fmt.Sprintf("Couldn't fetch latest info on address: %s", address), err.Error())
					continue
				}

				if currentInfo == nil || currentInfo.Amount != newInfo.Amount || currentInfo.SpendableAmount != newInfo.SpendableAmount {
					if currentInfo != nil {
						changeLog := ChangeLog{
							Address:            address,
							OldAmount:          currentInfo.Amount,
							NewAmount:          newInfo.Amount,
							OldSpendableAmount: currentInfo.SpendableAmount,
							NewSpendableAmount: newInfo.SpendableAmount,
							Delta:              int64(newInfo.Amount) - int64(currentInfo.Amount),
							SpendableDelta:     int64(newInfo.SpendableAmount) - int64(currentInfo.SpendableAmount),
							Timestamp:          time.Now().Unix(),
						}
						bytes, err := json.Marshal(changeLog)
						if err != nil {
							log.Printf("WATCHER: marshal error: %v", err)
						} else {
							log.Println(string(bytes))
						}
					}

					changes[address] = newInfo
				}
			}

			if len(changes) == 0 {
				continue
			}

			watchlistMu.Lock()
			for address, newInfo := range changes {
				v := newInfo
				watchlist[address] = &v
			}
			watchlistMu.Unlock()

		}
	}
}
