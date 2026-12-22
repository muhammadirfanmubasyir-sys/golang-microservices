# REST API

All services listen on port `8080` inside Docker Compose. Only the API Gateway is exposed on the host at `http://localhost:8080`; the other services are accessible on the Compose network.

## API Gateway

| Method | Route | Purpose | Authentication |
|---|---|---|---|
| `GET` | `/healthz` | Health check | None |
| `POST` | `/api/auth/token` | Issue a user JWT | `X-API-Key` |
| `GET` | `/api/products` | List products | User Bearer JWT |
| `GET` | `/api/products/:sku` | Get a product | User Bearer JWT |
| `POST` | `/api/orders` | Create an order | User Bearer JWT |
| `GET` | `/api/orders/:id` | Get the authenticated user's order | User Bearer JWT |

To issue a token, send `POST /api/auth/token` with `X-API-Key` and a JSON body:

```json
{"user_id":"demo"}
```

Use the returned token as `Authorization: Bearer <token>` on product and order routes. `/healthz` remains at the root for Compose health checks.

## server-discovery

| Method | Route | Purpose | Authentication |
|---|---|---|---|
| `GET` | `/healthz` | Health check | None |
| `POST` | `/services` | Register a service | Service JWT |
| `GET` | `/services/:name` | Look up a service | Service JWT |

## product

| Method | Route | Purpose | Authentication |
|---|---|---|---|
| `GET` | `/healthz` | Health check | None |
| `GET` | `/products` | List products | Service JWT |
| `GET` | `/products/:sku` | Get a product | Service JWT |

## inventory

| Method | Route | Purpose | Authentication |
|---|---|---|---|
| `GET` | `/healthz` | Health check | None |
| `GET` | `/inventory/:sku` | Read stock | Service JWT |
| `POST` | `/inventory/reservations` | Reserve stock | `order` service JWT |

Reservation request body:

```json
{"sku":"coffee","quantity":2}
```

## order

| Method | Route | Purpose | Authentication |
|---|---|---|---|
| `GET` | `/healthz` | Health check | None |
| `POST` | `/orders` | Create an order and request an inventory reservation | `api-gateway` service JWT |
| `GET` | `/orders/:id` | Read an order | `api-gateway` service JWT |

Order creation request body:

```json
{"sku":"coffee","quantity":2}
```

The gateway attaches the authenticated user ID when forwarding order requests. Order retrieval is limited to that user. Service-to-service endpoints use short-lived JWTs; client-facing product and order endpoints require a user JWT at the gateway.
