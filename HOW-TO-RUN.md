# Run and test the REST API

Start the services from the project directory:

```powershell
docker compose up --build -d
```

The API Gateway is available at `http://localhost:8080`. Get a user bearer token using the `AUTH_API_KEY` value from `.env` (the local default is `demo-auth-key`):

```powershell
$auth = Invoke-RestMethod http://localhost:8080/api/auth/token -Method Post `
  -Headers @{"X-API-Key"="demo-auth-key"} `
  -ContentType "application/json" -Body '{"user_id":"demo"}'
$token = $auth.token
$headers = @{Authorization="Bearer $token"}
```

Test product routes:

```powershell
Invoke-RestMethod http://localhost:8080/api/products -Headers $headers
Invoke-RestMethod http://localhost:8080/api/products/coffee -Headers $headers
```

Create and retrieve an order:

```powershell
$order = Invoke-RestMethod http://localhost:8080/api/orders -Method Post `
  -Headers $headers -ContentType "application/json" `
  -Body '{"sku":"coffee","quantity":2}'
$order
Invoke-RestMethod "http://localhost:8080/api/orders/$($order.id)" -Headers $headers
```

Creating an order exercises inventory reservation; a successful reservation returns an order with `status` set to `confirmed`. Inventory routes are internal to the Compose network and require service JWTs, so they cannot be called with the user token through the gateway.
