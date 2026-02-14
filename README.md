# MyWallet - Microservices Banking System

A modern, scalable microservices-based banking system built with Go, gRPC, Kafka, and Docker.

## 🏗️ Architecture

MyWallet is a distributed banking system consisting of multiple microservices:

- **User Service** - User management and authentication
- **Wallet Service** - Digital wallet operations
- **Transaction Service** - Money transfers and transactions
- **Notification Service** - Email and in-app notifications
- **Accounting Service** - Financial accounting and journal entries
- **API Gateway** - Single entry point for all services

## 🚀 Quick Start

### Prerequisites

- Docker & Docker Compose
- Go 1.21+
- Protocol Buffers compiler (`protoc`)

### Setup

1. **Clone the repository**:

   ```bash
   git clone https://github.com/your-username/my-wallet.git
   cd my-wallet
   ```

2. **Generate protobuf files**:

   ```bash
   ./generate-proto.sh
   ```

3. **Configure environment**:

   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

4. **Start all services**:

   ```bash
   docker compose up -d
   ```

5. **Verify services are running**:
   ```bash
   docker compose ps
   ```

## 📁 Project Structure

```
my-wallet/
├── proto/                    # Protocol Buffer definitions
├── pkg/pb/                   # Generated Go protobuf files
├── services/                 # Microservices
│   ├── user-service/
│   ├── wallet-service/
│   ├── transaction-service/
│   ├── notification-service/
│   ├── accounting-service/
│   └── api-gateway/
├── docker-compose.yaml       # Docker orchestration
├── generate-proto.sh        # Protobuf generation script
├── .env.example              # Environment variables template
└── README.md
```

## 🔧 Configuration

Each service has its own `.env.example` file. Copy and configure as needed:

```bash
# Example for notification service
cp services/notification-service/.env.example services/notification-service/.env
```

## 📊 Services Overview

### User Service

- User registration and authentication
- JWT token management
- Profile management

### Wallet Service

- Create and manage digital wallets
- Balance management
- Hold/release funds for transactions

### Transaction Service

- Process money transfers
- Transaction history
- Integration with wallet and accounting services

### Notification Service

- Send email notifications
- In-app notifications
- Event-driven via Kafka

### Accounting Service

- Double-entry bookkeeping
- Journal voucher management
- Chart of accounts

### API Gateway

- Unified API endpoint
- Request routing
- Authentication middleware

## 🛠️ Development

### Running Individual Services

```bash
# Run a specific service
cd services/user-service
go run cmd/server/main.go

# Run tests
go test ./...

# Build binary
go build -o user-service cmd/server/main.go
```

### Generating Protobuf Files

```bash
# Generate all protobuf files
./generate-proto.sh

# Or generate manually
protoc -I proto --go_out=paths=source_relative:pkg/pb --go-grpc_out=paths=source_relative:pkg/pb proto/**/*.proto
```

## 🐳 Docker Services

| Service              | Port  | Description       |
| -------------------- | ----- | ----------------- |
| PostgreSQL           | 5432  | Main database     |
| Kafka                | 9092  | Message broker    |
| API Gateway          | 8080  | Main API endpoint |
| User Service         | 50051 | gRPC service      |
| Wallet Service       | 50052 | gRPC service      |
| Transaction Service  | 50053 | gRPC service      |
| Notification Service | -     | kafka consumer    |
| Accounting Service   | 50054 | gRPC service      |

## 📝 API Documentation

### gRPC Endpoints

All services expose gRPC endpoints. Use tools like:

- [grpcurl](https://github.com/fullstorydev/grpcurl)
- [BloomRPC](https://github.com/uw-labs/bloomrpc)
- [Postman](https://www.postman.com/) (gRPC support)

### REST API (via API Gateway)

The API Gateway provides REST endpoints that proxy to gRPC services.

## 🧪 Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests for specific service
cd services/user-service && go test ./...
```

## 🔒 Security Considerations

- All passwords and secrets should be stored in environment variables
- JWT tokens for authentication
- Database connections use SSL in production
- API Gateway handles authentication and authorization

## 📈 Monitoring & Logging

- Structured logging with JSON format
- Health check endpoints for all services
- Docker health checks
- Kafka consumer lag monitoring

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Support

If you have any questions or issues, please:

- Open an issue on GitHub
- Check the documentation
- Review the existing issues

## 🗺️ Roadmap

- [ ] Web dashboard for users
- [ ] Mobile app support
- [ ] Advanced analytics
- [ ] Multi-currency support
- [ ] Internationalization
- [ ] Performance optimizations

---

**Built with ❤️ using Go, gRPC, Kafka, and Docker**
