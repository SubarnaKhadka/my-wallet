# -------- Build stage --------
FROM golang:1.25-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN mkdir -p /app/bin
RUN go build -o /app/bin/accounting-service ./services/accounting-service/cmd/server/main.go

# -------- Run stage --------
FROM alpine:latest
WORKDIR /app

COPY --from=builder /app/bin/accounting-service .
COPY services/accounting-service/.env .

EXPOSE 50054

CMD ["./accounting-service"]
