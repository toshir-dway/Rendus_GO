# URLWatch

Mini projet de backend en Go.

## Build

```bash
go build ./cmd/urlwatch
```

## Test

```bash
go test ./...
```

## Run

```bash
go run ./cmd/urlwatch
```

## API

POST /v1/checks

```bash
curl -X POST http://localhost:8080/v1/checks \
  -H 'Content-Type: application/json' \
  -d '{"urls":["https://example.com"],"options":{"concurrency":8,"timeout_ms":5000}}'
```

GET /v1/checks/{id}

```bash
curl http://localhost:8080/v1/checks/batch-1234567890
```

GET /healthz

```bash
curl http://localhost:8080/healthz
```
