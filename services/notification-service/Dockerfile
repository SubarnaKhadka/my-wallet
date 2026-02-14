# -------- Build stage --------
FROM golang:1.25.5-bookworm AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN mkdir -p /app/bin
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 \
    go build -o /app/bin/notification-service \
    ./services/notification-service/cmd/server/main.go

# -------- Run stage --------
FROM debian:bookworm-slim

WORKDIR /app

COPY --from=builder /app/bin/notification-service .
COPY services/notification-service/.env .

CMD ["./notification-service"]
