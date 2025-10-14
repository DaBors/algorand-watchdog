## Algorand Account Watchdog

A minimal REST service that lets you watch Algorand account addresses and logs a notification whenever a watched account's balance changes.

### Features
- **Add address to watchlist**: `PUT /watchlist/:address`
- **List watchlist and states**: `GET /watchlist`
- **Periodic checks**: Polls every 60 seconds (configurable) and updates state
- **Change notifications**: Logs when `amount` or `amount-without-pending-rewards` changes
- **Robust HTTP client**: Keep-alive and retry with exponential backoff

### Tech stack
- **Language**: Go
- **Web framework**: `github.com/labstack/echo/v4`
- **Algorand SDK (for validation)**: `github.com/algorand/go-algorand-sdk`
- **Env loader**: `github.com/joho/godotenv`

---

## Quick start

### Prerequisites
- Go (as declared in `go.mod`)

### Configure
Create a `.env` file in the project root:

```bash
NODE_URL=https://testnet-api.4160.nodely.dev
# Optional
PORT=8080
WATCH_INTERVAL_SECONDS=60
```

- **NODE_URL**: Base URL of an Algorand node HTTP API. For testnet, you can use `https://testnet-api.4160.nodely.dev`.
- **PORT**: Port to expose the HTTP server. Defaults to `8080`.
- **WATCH_INTERVAL_SECONDS**: How often to poll accounts. Defaults to `60`.

### Run

```bash
go run .
```

### Run with Docker
No `.env` is required to run with Docker.

```bash
docker compose up --build
```

You should see the server listening on the configured port and the background watcher starting.

---

## API

### Add an address
PUT `/watchlist/:address`

Validates the Algorand address and adds it to the in-memory watchlist. The initial account state is fetched asynchronously; until loaded, the item appears as `pending: true` in the list.

Request:
```bash
curl -X PUT "http://localhost:8080/watchlist/REPLACE_WITH_ADDRESS"
```

Response (201):
```json
{
  "error": null,
  "message": "Successfully created"
}
```

If the address is already present (idempotent):
```json
{
  "error": null,
  "message": "Address already in watchlist"
}
```

If the address is invalid (400):
```json
{
  "error": "<validation error message>",
  "message": null
}
```

### List the watchlist
GET `/watchlist`

Returns all addresses with the latest known values. Amounts are in microAlgos (stringified), ordered by address lexicographically.

Request:
```bash
curl "http://localhost:8080/watchlist"
```

Response (200):
```json
{
  "error": null,
  "message": "Successful request",
  "results": [
    {
      "address": "<ADDRESS>",
      "amount": "1000000",
      "spendableAmount": "1000000",
      "pending": false
    }
  ]
}
```

- **amount**: Account balance in microAlgos.
- **spendableAmount**: `amount-without-pending-rewards` in microAlgos.
- **pending**: `true` if the initial balance fetch has not completed yet.


### Remove an address
DELETE `/watchlist/:address`

Removes the address from the watchlist.

Request:
```bash
curl -X DELETE "http://localhost:8080/watchlist/REPLACE_WITH_ADDRESS"
```

Response (200):
```json
{
  "error": null,
  "message": "Successful request"
}
```

If the address is not found (404):
```json
{
  "error": "Address not found in watchlist",
  "message": null
}
```

### Health
GET `/health/live`

Returns a 200 status code if the service is running.

Request:
```bash
curl "http://localhost:8080/health/live"
```

Response (200):
```json
{
  "status": "alive",
  "timestamp": <unix timestamp>
}
```

---

## How it works

- **In-memory store**: A process-wide map keeps `address -> AccountInfo` protected by RWMutex.
- **Background watcher**: A goroutine ticks every `WATCH_INTERVAL_SECONDS` and fetches `GET /v2/accounts/:address` from the configured node. When a change is detected, it logs a line like:

```text
{"address":"<ADDR>","oldAmount":123,"newAmount":456,"oldSpendableAmount":100,"newSpendableAmount":430,"delta":333,"spendableDelta":330,"ts":<unix>}
```

- **Resilient networking**: All node requests go through a single `http.Client` with keep-alives and up to 5 retries with exponential backoff (capped at 5s between attempts).

---

## Design notes

- **Validation**: Addresses are validated with the Algorand SDK before insertion.
- **Async initialization**: After `PUT`, the initial fetch happens asynchronously to keep the endpoint fast; use `GET /watchlist` to observe when `pending` becomes `false`.
- **Configurability**: Interval and port are configurable via env; node URL is required.
- **Simplicity**: No persistence—state resets on process restart.

---

## Limitations and possible extensions

- Balance check is O(n) in the number of addresses in the watchlist, which can be a problem if the watchlist is large for node/network constraints. A possible solution is to fetch all the transactions that have happened
since the last balance check and:
  - Easier option, with less rpc calls: fetch only the balance of the addresses that have changed since the last balance check.
  - Harder option, with least amount of rpc calls: calculate the balance changes from the transactions
  - This will lower the number of node calls to only the amount of blocks that have been mined since the last balance check.
- Algorand nodes support msgpack responses, which are smaller and faster to decode than JSON. For high-frequency polling or large watchlists, switching to MsgPack would further reduce bandwidth and parsing overhead.
- No persistence or replication; single-process memory only.
- No pagination or filtering on the list endpoint.

---

## Tests

### Run
```bash
go test ./...
```

### What’s covered
- **Handlers**: `PUT /watchlist` (validation, create, idempotent), `GET /watchlist` (pending vs loaded), `DELETE /watchlist` (success, invalid, not found).
- **Node client**: JSON decode using an in-process HTTP server.
- **Watcher**: Interval parsing and background state update.

### How tests avoid external network
- Use an in-process `httptest.Server` and set `NODE_URL` via `t.Setenv(...)`, so calls hit the local fake server.
- Generate valid Algorand addresses with the SDK (`crypto.GenerateAccount().Address.String()`), avoiding hard-coded fixtures.
- Speed up the watcher by setting `WATCH_INTERVAL_SECONDS` to a small value in tests.

No `.env` is required to run tests; they set required env vars themselves.

---

## Manual testing tips

1. Pick one or more testnet addresses (fund via a testnet faucet if needed).
2. `PUT` them into the watchlist.
3. Transfer some testnet ALGOs to/from the watched addresses.
4. Watch the service logs for change notifications and confirm the values via `GET /watchlist`.
