# Go Microservices Observability

[![Go Version](https://img.shields.io/badge/Go-1.25-blue.svg)](https://golang.org)
[![Docker](https://img.shields.io/badge/Docker-Compose-blue.svg)](https://docker.com)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

A production-ready microservices architecture built with Go, featuring comprehensive observability through distributed tracing, metrics collection, and centralized logging. This project demonstrates modern cloud-native patterns and best practices for building scalable, observable distributed systems.

## 🏗️ Architecture Overview

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   API Gateway   │────│  Auth Service   │    │  Order Service  │
│     :8080       │    │     :8081       │    │     :8082       │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         └───────────────────────┼───────────────────────┘
                                 │
                    ┌─────────────────┐
                    │ Payment Service │
                    │     :8083       │
                    └─────────────────┘
```

### Core Services

- **🚪 API Gateway** - Request routing, load balancing, and service orchestration
- **🔐 Auth Service** - JWT-based authentication and user management
- **📦 Order Service** - Order processing and management
- **💳 Payment Service** - Payment processing and transaction handling
- **📚 Shared Libraries** - Common utilities for logging, tracing, and metrics

## 🔍 Observability Stack

| Component | Purpose | Port | Dashboard |
|-----------|---------|------|-----------|
| **Jaeger** | Distributed Tracing | 16686 | http://localhost:16686 |
| **Prometheus** | Metrics Collection | 9090 | http://localhost:9090 |
| **Grafana** | Visualization & Dashboards | 3000 | http://localhost:3000 |
| **Loki** | Log Aggregation | 3100 | - |
| **Promtail** | Log Shipping | - | - |

## ✨ Key Features

### 🔍 **Distributed Tracing**
- OpenTelemetry integration with W3C Trace Context propagation
- End-to-end request tracing across all microservices
- Trace correlation with logs and metrics
- Performance bottleneck identification

### 📊 **Metrics & Monitoring**
- Prometheus metrics collection
- Custom business metrics
- Service health monitoring
- Real-time alerting capabilities

### 📝 **Structured Logging**
- JSON structured logging with Zap
- Centralized log aggregation with Loki
- Trace ID correlation in logs
- Log-based alerting and analysis

### 🔐 **Security**
- JWT-based authentication
- Service-to-service authentication
- Secure token validation
- CORS and security headers

### 🐳 **Cloud Native**
- Docker containerization
- Docker Compose orchestration
- Health checks and graceful shutdown
- Environment-based configuration

## 🚀 Quick Start

### Prerequisites

- **Go 1.25+**
- **Docker & Docker Compose**
- **Git**

### 1. Clone the Repository

```bash
git clone https://github.com/yourusername/go-microservices-observability.git
cd go-microservices-observability
```

### 2. Start the Stack

```bash
# Build and start all services
docker-compose up --build

# Or run in background
docker-compose up --build -d
```

### 3. Verify Services

```bash
# Check service health
curl http://localhost:8080/health

# Register a user
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123"}'

# Login and get token
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123"}'
```

## 📊 Access Dashboards

| Service | URL | Description |
|---------|-----|-------------|
| **API Gateway** | http://localhost:8080 | Main application entry point |
| **Jaeger UI** | http://localhost:16686 | Distributed tracing dashboard |
| **Grafana** | http://localhost:3000 | Metrics and logs visualization |
| **Prometheus** | http://localhost:9090 | Metrics collection and queries |

### Default Credentials
- **Grafana**: admin/admin (change on first login)

## 🔧 API Documentation

### Authentication Endpoints

```bash
# Register a new user
POST /auth/register
{
  "username": "string",
  "password": "string"
}

# Login user
POST /auth/login
{
  "username": "string", 
  "password": "string"
}
# Returns: {"token": "jwt_token"}

# Validate token
GET /auth/validate
Authorization: Bearer <token>
```

### Order Management

```bash
# Create order (requires authentication)
POST /orders
Authorization: Bearer <token>
{
  "item_id": "string"
}

# List user orders
GET /orders
Authorization: Bearer <token>
```

### Payment Processing

```bash
# Process payment (requires authentication)
POST /payments
Authorization: Bearer <token>
{
  "amount": 100.00,
  "currency": "USD"
}
```

## 🏗️ Development

### Local Development Setup

```bash
# Install dependencies
go mod download

# Run individual service
cd auth-service
go run main.go

# Run with environment variables
JWT_SECRET=your-secret-key go run main.go
```

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `JAEGER_URL` | Jaeger collector endpoint | `localhost:4318` |
| `JWT_SECRET` | JWT signing secret | `secret` |
| `ORDER_SERVICE_URL` | Order service URL | `http://localhost:8082` |
| `AUTH_SERVICE_URL` | Auth service URL | `http://localhost:8081` |
| `PAYMENT_SERVICE_URL` | Payment service URL | `http://localhost:8083` |

### Project Structure

```
go-microservices-observability/
├── api-gateway/           # API Gateway service
│   ├── proxy/            # Reverse proxy implementation
│   ├── main.go           # Service entry point
│   └── Dockerfile        # Container definition
├── auth-service/         # Authentication service
│   ├── handlers/         # HTTP handlers
│   ├── jwt/             # JWT utilities
│   ├── middleware/      # Authentication middleware
│   └── main.go          # Service entry point
├── order-service/        # Order management service
├── payment-service/      # Payment processing service
├── shared/              # Shared libraries
│   ├── logger/          # Structured logging
│   ├── metrics/         # Prometheus metrics
│   └── tracing/         # OpenTelemetry tracing
├── prometheus/          # Prometheus configuration
├── grafana/            # Grafana dashboards
├── loki/               # Loki configuration
└── docker-compose.yml   # Service orchestration
```

## 🔍 Observability Features

### Distributed Tracing

Every request generates a unique trace ID that flows through all services:

```json
{
  "trace_id": "f5c18b99a60d273721fa836d11d737fa",
  "span_id": "401f4a19e1932142",
  "service": "api-gateway",
  "message": "Processing request"
}
```

### Metrics Collection

Key metrics tracked:
- Request duration and count
- Error rates and status codes
- Service health and uptime
- Custom business metrics

### Structured Logging

All logs include:
- Timestamp and log level
- Service name and environment
- Trace and span IDs for correlation
- Structured fields for analysis

## 🧪 Testing

### Manual Testing

```bash
# Test complete flow
./scripts/test-flow.sh

# Load testing
./scripts/load-test.sh
```

### API Testing with curl

```bash
# Complete user journey
TOKEN=$(curl -s -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123"}' | jq -r '.token')

curl -X POST http://localhost:8080/orders \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"item_id":"laptop-123"}'

curl -X POST http://localhost:8080/payments \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"amount":999.99,"currency":"USD"}'
```

## 🚀 Production Deployment

### Docker Swarm

```bash
docker stack deploy -c docker-compose.yml microservices
```

### Kubernetes

```bash
# Apply Kubernetes manifests
kubectl apply -f k8s/
```

### Environment Configuration

For production deployment:

1. **Set secure JWT secrets**
2. **Configure external databases**
3. **Set up proper TLS certificates**
4. **Configure monitoring alerts**
5. **Set resource limits and requests**

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [OpenTelemetry](https://opentelemetry.io/) for distributed tracing
- [Prometheus](https://prometheus.io/) for metrics collection
- [Grafana](https://grafana.com/) for visualization
- [Jaeger](https://www.jaegertracing.io/) for tracing UI
- [Gin](https://gin-gonic.com/) for HTTP framework
- [Zap](https://github.com/uber-go/zap) for structured logging

## 📞 Support

For questions and support:
- 📧 Email: your.email@example.com
- 🐛 Issues: [GitHub Issues](https://github.com/yourusername/go-microservices-observability/issues)
- 💬 Discussions: [GitHub Discussions](https://github.com/yourusername/go-microservices-observability/discussions)

---

⭐ **Star this repository if you find it helpful!**
