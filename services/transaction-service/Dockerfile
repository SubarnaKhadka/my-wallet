# ------------------Build Stage --------------------------
FROM golang:1.25.5-bookworm AS builder
WORKDIR /app 

COPY go.mod go.sum ./
RUN go mod download 

COPY ../ ./
RUN mkdir -p /app/bin 
RUN go build -o /app/bin/transaction-service ./services/transaction-service/cmd/server/main.go

# ------------------------------Run Stage ------------------
FROM debian:bookworm-slim
WORKDIR /app 

COPY --from=builder /app/bin/transaction-service .
COPY services/transaction-service/.env .

EXPOSE 50053 

CMD ["./transaction-service"]
