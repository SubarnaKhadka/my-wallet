# -------- Build stage --------
FROM golang:1.25-alpine AS builder
WORKDIR /app 

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN mkdir -p /app/bin
RUN go build -o /app/bin/api-gateway ./services/api-gateway/cmd/api/main.go

# -------- Run stage --------
FROM alpine:latest
WORKDIR /app 

COPY --from=builder /app/bin/api-gateway .
COPY services/api-gateway/.env .

EXPOSE 8080

CMD [ "./api-gateway"]