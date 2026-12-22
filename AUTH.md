# Authentication

The project uses an API key to issue user tokens and signed JSON Web Tokens (JWTs) to authenticate user and service requests. JWTs use the HS256 algorithm and the shared `JWT_SECRET`.

## Token claims and lifetime

Tokens include:

- `kind`: `user` or `service`
- `sub`: the user ID or calling service name
- `iss`: `golang-microservices-prototype`
- `iat`: issue time
- `exp`: expiration time

User tokens are valid for one hour. Service-to-service tokens are valid for one minute. The authentication middleware accepts only HS256 tokens and validates the signature, issuer, expiration, token kind, and—where required—the subject.

## User token flow

1. A client sends `POST /api/auth/token` to the API Gateway with an `X-API-Key` header and a JSON body containing a `user_id`:

   ```http
   X-API-Key: <AUTH_API_KEY>
   Content-Type: application/json
   ```

   ```json
   {"user_id":"demo"}
   ```

2. The gateway compares the supplied key to `AUTH_API_KEY` using a constant-time comparison. The `user_id` is required and limited to 128 characters.
3. If valid, the gateway returns a user JWT. Clients send it on protected gateway routes as:

   ```http
   Authorization: Bearer <token>
   ```

The gateway requires a valid `user` token for product and order routes. The token subject becomes the authenticated user ID.

Example success response:

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJraW5kIjoidXNlciIsImlzcyI6ImdvbGFuZy1taWNyb3NlcnZpY2VzLXByb3RvdHlwZSIsInN1YiI6ImRlbW8iLCJpYXQiOjE3OTc5MDg0MDAsImV4cCI6MTc5NzkxMjAwMH0.c2lnbmF0dXJlLW9taXR0ZWQ",
  "token_type": "Bearer",
  "expires_in": 3600
}
```

The JWT consists of a base64url-encoded header, claims, and signature, separated by periods. The example's decoded header is `{"alg":"HS256","typ":"JWT"}`. Its claims identify `demo` as a user and include the project issuer and issue/expiration times. The final segment above is only a placeholder, so this illustrative token will not pass signature validation; the endpoint returns a real signature created with the configured `JWT_SECRET`.

## Service-to-service authentication

When calling another internal service, a service creates a short-lived JWT with `kind: service` and its own name as the subject. In the examples below, `<service-jwt>` means a valid token signed with `JWT_SECRET`, with the indicated subject. The receiving service validates the token; restricted routes also check the caller's subject.

### Server Discovery

Each backend service registers its address with Server Discovery, and services that need an upstream resolve it there. Both registration and lookup require a service JWT. For example, Product registers itself with a token whose subject is `product`:

```http
POST /services
Authorization: Bearer <service-jwt with sub=product>
Content-Type: application/json

{"name":"product","url":"http://product:8080"}
```

The API Gateway can look up Product using a token whose subject is `api-gateway`:

```http
GET /services/product
Authorization: Bearer <service-jwt with sub=api-gateway>
```

Discovery accepts any valid service token for these routes.

### API Gateway

The gateway resolves Product and Order via Discovery, then calls the resolved service using a service token with subject `api-gateway`. For example, it forwards an authenticated user's order request to Order:

```http
POST /orders
Authorization: Bearer <service-jwt with sub=api-gateway>
X-User-ID: demo
Content-Type: application/json

{"sku":"coffee","quantity":2}
```

Order requires the caller subject to be `api-gateway`. Product routes also accept this token because they allow any valid service identity.

### Product

Product registers with Discovery at startup. It does not call another business service. Its product routes accept any valid service token; for example, Inventory checks that a SKU exists using a token whose subject is `inventory`:

```http
GET /products/coffee
Authorization: Bearer <service-jwt with sub=inventory>
```

### Inventory

Inventory registers with Discovery and calls Product to verify a SKU before reserving it. It signs that request with subject `inventory` (as shown above). Inventory's reservation endpoint is restricted to Order:

```http
POST /inventory/reservations
Authorization: Bearer <service-jwt with sub=order>
Content-Type: application/json

{"sku":"coffee","quantity":2}
```

The inventory read route (`GET /inventory/:sku`) accepts any valid service token.

### Order

Order registers with Discovery and receives client requests forwarded by the API Gateway. Its routes require a service token whose subject is `api-gateway`; the gateway also supplies the authenticated user ID in `X-User-ID`.

To reserve inventory, Order resolves Inventory through Discovery and sends:

```http
POST /inventory/reservations
Authorization: Bearer <service-jwt with sub=order>
Content-Type: application/json

{"sku":"coffee","quantity":2}
```

## Gateway identity propagation

After validating a user's JWT, the gateway forwards the request to the selected backend with a newly signed `api-gateway` service JWT. It also forwards the authenticated user ID in the `X-User-ID` header. The Order service uses that ID to associate new orders with their owner and to restrict order retrieval to that user.

## Health checks and configuration

Each service exposes an unauthenticated `GET /healthz` route for health checks. Configure `JWT_SECRET` and `AUTH_API_KEY` through the environment or `.env` file. Do not use the development defaults or expose them outside local prototyping.

## Limitations

This authentication setup is intended for a prototype. All services share one JWT secret, and the project does not provide an external identity provider, token refresh flow, key rotation, or per-service signing keys. Anyone holding the API key can request a user token, so protect and rotate it appropriately.
