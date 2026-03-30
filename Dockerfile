# Stage 1: Build
FROM golang AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /dogs-api ./cmd/server

# Stage 2: Run
FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /dogs-api .
COPY data/dogs.json ./data/dogs.json
EXPOSE 8080
ENV GIN_MODE=release
ENV DATA_PATH=/app/data/dogs.json
ENTRYPOINT ["./dogs-api"]
