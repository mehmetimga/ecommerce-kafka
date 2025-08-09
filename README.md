# E-Commerce Microservices Platform

A modern, scalable e-commerce platform built with microservices architecture using Go, Rust, and TypeScript.

## Architecture Overview

```
┌─────────────────┐     ┌─────────────────┐
│   Admin UI      │     │  Mobile App     │
│   (Next.js)     │     │   (Flutter)     │
└────────┬────────┘     └────────┬────────┘
         │                       │
         └───────────┬───────────┘
                     │
              ┌──────▼──────┐
              │ Kong Gateway │
              │  (Port 8000) │
              └──────┬──────┘
                     │
     ┌───────────────┼───────────────┐
     │               │               │
┌────▼────┐    ┌────▼────┐    ┌────▼────┐
│  Auth   │    │  Users  │    │Products │
│Service  │    │Service  │    │Service  │
│   (Go)  │    │   (Go)  │    │   (Go)  │
└─────────┘    └─────────┘    └─────────┘
```

## Tech Stack

### Backend
- **Go**: Auth, Users, Products, Stock services
- **Rust**: Cart, Orders, Shipping, Notification services
- **PostgreSQL**: Primary database
- **MongoDB**: Cart service database
- **Redis**: Caching layer
- **Apache Kafka**: Event streaming
- **Kong**: API Gateway

### Frontend
- **Next.js 15**: Admin dashboard
- **Flutter**: Mobile application
- **TypeScript**: Type safety
- **Tailwind CSS**: Styling

## Services

| Service | Port | Technology | Database |
|---------|------|------------|----------|
| Kong Gateway | 8000 | Kong | PostgreSQL |
| Auth Service | 3001 | Go | PostgreSQL + Redis |
| Users Service | 3010 | Go | PostgreSQL |
| Products Service | 3009 | Go | PostgreSQL + Redis |
| Stock Service | 3008 | Go | PostgreSQL |
| Cart Service | 3005 | Rust | MongoDB |
| Orders Service | 3006 | Rust | PostgreSQL |
| Shipping Service | 3012 | Rust | PostgreSQL |
| Notification Service | 3007 | Rust | Kafka Consumer |
| Admin UI | 3100 | Next.js | - |

## Quick Start

### Prerequisites
- Docker & Docker Compose
- Go 1.21+
- Rust 1.70+
- Node.js 20+
- Flutter 3.0+

### Setup

1. Clone the repository:
```bash
git clone <repository-url>
cd ecommerce-kafka
```

2. Copy environment variables:
```bash
cp .env.example .env
```

3. Start infrastructure services:
```bash
docker-compose up -d postgres mongodb redis kafka kong
```

4. Run database migrations:
```bash
docker exec -i ecommerce-postgres psql -U postgres < database/migrations/001_init_databases.sql
```

5. Start microservices:
```bash
# In separate terminals:
cd services/auth-service && go run main.go
cd services/users-service && go run main.go
cd services/products-service && go run main.go
cd services/cart-service && cargo run
cd services/orders-service && cargo run
# ... etc
```

6. Start Admin UI:
```bash
cd admin-ui
npm install
npm run dev
```

7. Start Mobile App:
```bash
cd mobile-app
flutter pub get
flutter run
```

## Development

### Service Development

Each service follows a standard structure:
```
service-name/
├── Dockerfile
├── main.go (or main.rs for Rust)
├── config/
├── handlers/
├── models/
├── repository/
├── services/
└── utils/
```

### API Documentation

API documentation is available via Kong Admin API:
- Gateway: http://localhost:8000
- Admin API: http://localhost:8001

### Testing

Run tests for each service:
```bash
# Go services
go test ./...

# Rust services
cargo test

# Admin UI
npm test
```

## Docker Commands

```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f [service-name]

# Stop all services
docker-compose down

# Clean up everything (including volumes)
docker-compose down -v
```

## Kafka Topics

- `order-created`: Published when new order is created
- `order-updated`: Published when order status changes
- `inventory-updated`: Published when stock levels change
- `shipment-created`: Published when shipment is initiated

## Security

- JWT-based authentication
- Role-based access control (RBAC)
- API rate limiting via Kong
- Input validation and sanitization
- SQL injection prevention
- XSS protection

## Monitoring

- Health checks: `/health` endpoint on each service
- Logs: Structured JSON logging
- Metrics: Prometheus-compatible metrics (planned)

## Contributing

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Push to the branch
5. Open a pull request

## License

MIT License - see LICENSE file for details