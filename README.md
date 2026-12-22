# Go microservices prototype

This project is a Go microservices prototype for a small product and order system. It is organized as one monorepo containing five containerized services plus PostgreSQL:

- **API Gateway** — Public entry point; validates API keys and user JWTs, then proxies requests to backend services.
- **Server Discovery** — In-memory service registry that allows services to register their addresses and resolve other services.
- **Product** — Manages the seeded product catalog and exposes product information.
- **Inventory** — Tracks stock and atomically reserves inventory using PostgreSQL row locks.
- **Order** — Creates orders and calls the Inventory service to reserve stock.

The project uses **Go 1.25**, **Gin**, **GORM**, **PostgreSQL**, **Zerolog**, **HS256 JWT authentication**, Docker, and Docker Compose.

## Request flow

1. The Server Discovery service starts an in-memory registry, and each service registers its container URL using a service JWT.
2. The client requests a user JWT from `POST /api/auth/token` using an API key.
3. The API Gateway validates the user JWT and resolves the requested backend through Server Discovery.
4. The gateway forwards product requests to the Product service or order requests to the Order service with a short-lived service JWT.
5. The Order service creates a pending order and resolves the Inventory service through Server Discovery.
6. It calls Inventory with a service JWT; Inventory verifies the product and reserves stock.
7. The order becomes `confirmed`, `rejected`, or `failed`.

Service-to-service communication uses short-lived service JWTs, while client-facing product and order routes require a user JWT.

## Architecture notes

- Only the API Gateway is exposed to the host; internal services communicate over the Compose network.
- Services register container URLs with Server Discovery at startup.
- Each service uses GORM to manage its own tables in the shared PostgreSQL database.
- Order retrieval is limited to the authenticated user that created the order.
- Inventory reservations are performed atomically and reject unknown products or insufficient stock.

This is a prototype rather than a fully transactional commerce system. Server discovery is in-memory and resets when its container restarts, and Order and Inventory do not share a distributed transaction.

## Dockerfile

The `Dockerfile` builds and packages a Go microservice as a small container image using a multi-stage build.

- **Build stage:** Uses `golang:1.25-alpine`, downloads dependencies, and compiles the service selected by the `SERVICE` build argument.
- **Runtime stage:** Uses `alpine:3.20` and copies only the compiled binary into a non-root container.

Docker Compose passes values such as `product`, `order`, or `api-gateway` as `SERVICE`, allowing the same Dockerfile to build every service. The resulting image exposes port `8080` and runs the compiled binary directly.

The build command generates the executable at `/app/service` in the build stage:

```dockerfile
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/service ./cmd/${SERVICE}
```

The runtime stage copies that executable into the final image at `/service`:

```dockerfile
COPY --from=build /app/service /service
```

`ENTRYPOINT ["/service"]` then runs the executable when the container starts.

## Run

Docker Compose starts PostgreSQL and all five services. The gateway is available at `http://localhost:8080`.

```sh
docker compose up --build
```

Compose reads the root `.env` file automatically. Copy `.env.example` to `.env` to start with the template, then configure the database, service ports, `JWT_SECRET`, and `AUTH_API_KEY` there. The checked-in `.env` defaults are only for local prototyping; replace the passwords, API key, and JWT secret before exposing the services.

## Try it

Get a development user token:

```powershell
$tokenResponse = Invoke-RestMethod -Uri http://localhost:8080/api/auth/token `
  -Method Post -Headers @{"X-API-Key"="demo-auth-key"} `
  -ContentType "application/json" -Body '{"user_id":"demo"}'
$token = $tokenResponse.token
```

Read seeded products or create an order:

```powershell
Invoke-RestMethod http://localhost:8080/api/products `
  -Headers @{Authorization="Bearer $token"}

Invoke-RestMethod http://localhost:8080/api/orders -Method Post `
  -Headers @{Authorization="Bearer $token"} -ContentType "application/json" `
  -Body '{"sku":"coffee","quantity":2}'
```

The seeded catalog contains `coffee`, `tea`, and `mug`. Inventory starts with 100 coffees, 100 teas, and 50 mugs. An order reserves stock atomically; unknown products, missing stock, and insufficient stock are rejected. You can retrieve an order with `GET /orders/{id}` using the same user token.

The gateway issues user JWTs using the API key. Internal service requests use short-lived service JWTs. Services register their container URLs with the in-memory discovery service at startup; Compose DNS supplies network routing.

This is a prototype, not a fully transactional commerce system: the order and inventory databases do not share a distributed transaction, and the registry resets when its container restarts. Each service currently uses its own tables in the shared PostgreSQL database.

## Compile

From the project root, with Go 1.25 installed, compile all packages and service entry points:

```powershell
go build ./...
```

This checks that the code builds but does not produce separate executables for every service. To build a runnable executable for one service, specify its `cmd` directory:

```powershell
go build -o api-gateway.exe .\cmd\api-gateway
```

Replace `api-gateway` with `server-discovery`, `product`, `inventory`, or `order` to build another service. Alternatively, `docker compose build` uses the `Dockerfile` to build container images for all services.

## Local checks

```powershell
go test ./...
```
