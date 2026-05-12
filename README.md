# XORM + Gin + gRPC Project Structure

## Directory Structure

```
myproject/
├── cmd/
│   ├── server/
│   │   └── main.go                 # Entry point for server (gRPC + HTTP)
│   ├── migrate/
│   │   └── main.go                 # Database migration CLI
│   └── client/
│       └── main.go                 # gRPC client for testing
│
├── internal/
│   ├── domain/                     # Business entities
│   │   ├── user/
│   │   │   ├── entity.go          # User model
│   │   │   └── interface.go       # Repository interface
│   │   └── product/
│   │       ├── entity.go
│   │       └── interface.go
│   │
│   ├── service/                    # Business logic layer
│   │   ├── user_service.go        # User business logic
│   │   └── product_service.go
│   │
│   ├── repository/                 # Data access layer (XORM)
│   │   ├── user_repo.go           # User repository implementation
│   │   ├── product_repo.go
│   │   └── base_repo.go           # Base repository helpers
│   │
│   ├── handler/                    # gRPC service implementations
│   │   ├── user_handler.go        # gRPC user service
│   │   └── product_handler.go
│   │
│   ├── api/                        # REST API handlers (Gin)
│   │   ├── router.go              # Route setup
│   │   ├── middleware.go          # Auth, logging, CORS
│   │   ├── user_routes.go         # User REST endpoints
│   │   └── product_routes.go
│   │
│   ├── database/                   # Database configuration
│   │   ├── connection.go          # XORM engine setup
│   │   └── migrations/            # Migration definitions
│   │       ├── migrations.go      # All migrations registry
│   │       ├── m001_create_users.go
│   │       ├── m002_create_products.go
│   │       ├── m003_add_indexes.go
│   │       └── m004_create_orders.go
│   │
│   ├── config/
│   │   ├── config.go              # Configuration management
│   │   └── tls.go                 # TLS setup
│   │
│   ├── logger/
│   │   └── logger.go              # Logging setup
│   │
│   └── util/
│       ├── errors.go
│       └── helpers.go
│
├── proto/
│   ├── user/
│   │   ├── user.proto
│   │   ├── user.pb.go
│   │   └── user_grpc.pb.go
│   └── product/
│       ├── product.proto
│       ├── product.pb.go
│       └── product_grpc.pb.go
│
├── certs/                          # TLS certificates
│   ├── server.crt
│   ├── server.key
│   └── generate_certs.sh
│
├── config/
│   ├── config.yaml
│   ├── config.dev.yaml
│   └── config.prod.yaml
│
├── docker/
│   ├── Dockerfile
│   └── docker-compose.yml
│
├── test/
│   ├── integration_test.go
│   └── fixtures/
│
├── Makefile
├── go.mod
├── go.sum
├── .env.example
├── .gitignore
└── README.md
```
