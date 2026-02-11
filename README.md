# Connect RPC Auth Service

Minimal authentication service using Connect RPC with JWT tokens and PostgreSQL.

## How Connect RPC Works
```
┌─────────────────┐
│   .proto file   │ (Source of truth)
└────────┬────────┘
         │ buf generate
         ▼
┌─────────────────┐     ┌──────────────────┐
│  greet.pb.go    │────▶│ Request/Response │
│  (protoc-gen-go)│     │ structs          │
└─────────────────┘     └──────────────────┘
┌─────────────────┐     ┌──────────────────┐
│greet.connect.go │────▶│ Handler interface│
│(protoc-gen-    │     │ Client constructor│
│  connect-go)    │     │                  │
└─────────────────┘     └──────────────────┘
```
Connect RPC is a simple, modern RPC framework that works over HTTP/1.1 and HTTP/2:

1. **Define Service in Proto** - Write service definitions in `.proto` files
2. **Generate Code** - `buf generate` creates Go server/client code
3. **Implement Handlers** - Write business logic implementing the generated interface
4. **Register & Serve** - Mount handlers to HTTP server

**Key Benefits:**
- Works with standard HTTP (no special proxies needed)
- Compatible with gRPC, gRPC-Web, and Connect protocols
- Type-safe with Protocol Buffers
- Simple curl-friendly JSON API

**Architecture:**
```
proto/auth/v1/auth.proto          → Define service & messages
        ↓ (buf generate)
gen/proto/auth/v1/                → Generated types & interfaces
        ↓ (implement)
internal/auth/service.go          → Business logic
        ↓ (register)
cmd/server/main.go                → HTTP server
```

**Buf Configuration:**
- `buf.yaml` - Linting and breaking change detection rules for proto files
- `buf.gen.yaml` - Code generation config (which plugins to use, output paths)

**How Business Logic Interacts with Generated Code:**

1. **Proto Definition** (`proto/auth/v1/auth.proto`):
```protobuf
service AuthService {
  rpc Login(LoginRequest) returns (LoginResponse) {}
}
```

2. **Generated Interface** (`gen/proto/auth/v1/authv1connect/`):
```go
// Connect generates this interface
type AuthServiceHandler interface {
  Login(context.Context, *connect.Request[authv1.LoginRequest]) 
    (*connect.Response[authv1.LoginResponse], error)
}
```

3. **Your Implementation** (`internal/auth/service.go`):
```go
type AuthService struct { db *db.DB }

// Implement the generated interface
func (s *AuthService) Login(ctx context.Context, 
  req *connect.Request[authv1.LoginRequest]) 
  (*connect.Response[authv1.LoginResponse], error) {
  
  // Access request: req.Msg.Email, req.Msg.Password
  // Return response: connect.NewResponse(&authv1.LoginResponse{...})
}
```

4. **Register Handler** (`cmd/server/main.go`):
```go
path, handler := authv1connect.NewAuthServiceHandler(authService)
mux.Handle(path, handler)  // Mounts to /auth.v1.AuthService/*
```

## Setup

### Using Docker Compose (Recommended)
```bash
make generate
docker-compose up --build
```

### Manual Setup

1. Start PostgreSQL:
```bash
docker run --name postgres -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=authdb -p 5432:5432 -d postgres
```

2. Install dependencies:
```bash
make install
go mod download
```

3. Generate code from proto:
```bash
make generate
```

4. Run server:
```bash
make run
```

Server runs on `http://localhost:8080`

## Environment Variables

- `DB_HOST` (default: localhost)
- `DB_PORT` (default: 5432)
- `DB_USER` (default: postgres)
- `DB_PASSWORD` (default: postgres)
- `DB_NAME` (default: authdb)

## Endpoints

- `POST /auth.v1.AuthService/Signup` - Create new user
- `POST /auth.v1.AuthService/Login` - Login and get tokens
- `POST /auth.v1.AuthService/ValidateToken` - Validate JWT token

## Example Usage

### Signup
```bash
curl -X POST http://localhost:8080/auth.v1.AuthService/Signup \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

### Login
```bash
curl -X POST http://localhost:8080/auth.v1.AuthService/Login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

### Validate Token
```bash
curl -X POST http://localhost:8080/auth.v1.AuthService/ValidateToken \
  -H "Content-Type: application/json" \
  -d '{"token":"YOUR_ACCESS_TOKEN"}'
```
