# Dogs Breed Manager API

A RESTful web API and GUI for managing dog breeds, built with Go and the Gin framework.

## Quick Start

### Run Locally

```bash
# Build and run
make run

# Or manually
go build -o dogs-api ./cmd/server
./dogs-api
```

Open http://localhost:8080 in your browser.

### Run with Docker

```bash
# Start with docker-compose
make docker-up

# Or manually
docker-compose up --build -d
```

### Run Tests

```bash
make test
```

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | HTTP listen port |
| `DATA_PATH` | `./data/dogs.json` | Path to JSON data file |
| `GIN_MODE` | `debug` | Gin mode (debug/release/test) |

## API Reference

Base URL: `http://localhost:8080/api/v1`

### List All Breeds

```bash
GET /api/v1/breeds
GET /api/v1/breeds?sort=desc
```

### Search Breeds

```bash
GET /api/v1/breeds/search?q=terr
```

### Get Single Breed

```bash
GET /api/v1/breeds/poodle
```

### Create Breed

```bash
curl -X POST http://localhost:8080/api/v1/breeds \
  -H "Content-Type: application/json" \
  -d '{"name": "husky", "subBreeds": ["siberian"]}'
```

### Update Breed (Replace Sub-breeds)

```bash
curl -X PUT http://localhost:8080/api/v1/breeds/poodle \
  -H "Content-Type: application/json" \
  -d '{"subBreeds": ["miniature", "standard", "toy", "teacup"]}'
```

### Delete Breed

```bash
curl -X DELETE http://localhost:8080/api/v1/breeds/pug
```

### Add Sub-breed

```bash
curl -X POST http://localhost:8080/api/v1/breeds/labrador/sub-breeds \
  -H "Content-Type: application/json" \
  -d '{"subBreed": "chocolate"}'
```

### Delete Sub-breed

```bash
curl -X DELETE http://localhost:8080/api/v1/breeds/poodle/sub-breeds/toy
```

### Random Breed

```bash
GET /api/v1/breeds/random
```

### Stats

```bash
GET /api/v1/stats
```

### Health Check

```bash
GET /health
```

## Architecture

```
cmd/server/          - Application entry point
internal/
  model/             - Domain types and validation
  repository/        - Data access (JSON file persistence)
  service/           - Business logic
  handler/           - HTTP handlers (Gin)
  middleware/         - Logging, CORS
```

**Persistence**: Data is stored in a JSON file with an in-memory cache protected by `sync.RWMutex`. Writes use atomic temp-file-then-rename to prevent corruption.

**Frontend**: Vanilla JS single-page app embedded in the binary via `go:embed`. No build tools required.


## Implemented Bonus Features

- **Dog images**: Fetches random breed photos from the Dog CEO API in the detail panel
- **Search with highlighting**: Real-time filtering with matched text highlighted
- **Live statistics**: Header badge showing breed/sub-breed counts, updates on every mutation
- **Undo delete**: Toast notification with 5-second undo window after deleting a breed
- **Inline sub-breed editing**: Add/remove sub-breeds directly from the detail panel
- **Request ID middleware**: Every response includes an `X-Request-ID` header for tracing

## Future Improvements

Given more time, the following enhancements would further showcase production readiness:

### API & Backend
- **Pagination**: Add `?page=1&limit=20` query parameters to `GET /breeds` for large datasets
- **Swagger/OpenAPI documentation**: Auto-generate interactive API docs using `swaggo/swag`
- **Rate limiting**: Add request throttling middleware to prevent abuse
- **Authentication**: JWT or API key-based auth for write operations (POST/PUT/DELETE)
- **Metrics endpoint**: Expose Prometheus metrics (`/metrics`) for monitoring request latency, error rates, and breed counts
- **Websocket support**: Real-time updates pushed to all connected clients when data changes

### Data & Persistence
- **Database migration**: Swap JSON file for SQLite or PostgreSQL for better concurrency and query capabilities
- **Backup/restore API**: Endpoints to export and import the full dataset as JSON
- **Audit log**: Track who changed what and when (create/update/delete history)
- **Data validation improvements**: Breed name length limits, max sub-breeds per breed, duplicate detection across sub-breeds
