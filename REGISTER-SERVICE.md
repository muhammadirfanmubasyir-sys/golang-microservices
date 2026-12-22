# Service Registration

Product, inventory, and order register with `server-discovery` during startup through `discovery.Client.Register`, implemented in `internal/discovery/client.go:32`.

Registration call sites:

- Product: `cmd/product/main.go:37`
- Inventory: `cmd/inventory/main.go:37`
- Order: `cmd/order/main.go:26`

The discovery service accepts registrations at `internal/discovery/server.go:28`. The API Gateway does not register itself; it looks up product and order services to proxy requests. The discovery service is the registry, so it does not register with itself.
