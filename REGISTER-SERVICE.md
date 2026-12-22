# Service Registration

Product, inventory, and order register with `server-discovery` during startup through `discovery.Client.Register`, implemented in `internal/discovery/client.go:32`.

Registration call sites:

- Product: `cmd/product/main.go:37`
- Inventory: `cmd/inventory/main.go:37`
- Order: `cmd/order/main.go:26`

The discovery service accepts registrations at `internal/discovery/server.go:28`. The API Gateway does not register itself; it looks up product and order services to proxy requests. The discovery service is the registry, so it does not register with itself.

The registry protects its internal routes with `auth.Require(secret, "service", "")`. This middleware requires a valid bearer JWT with `kind: service`, signed with the configured `JWT_SECRET`. The empty subject argument means it does not restrict access to a particular service name: any service identity with a valid token can register a service or look up a service URL. The `/healthz` route is outside this authenticated route group.

The registry's service map is protected by `sync.RWMutex`. Lookups use `RLock`/`RUnlock`, allowing concurrent reads; registration uses `Lock`/`Unlock`, giving the writer exclusive access. This prevents concurrent requests from accessing or modifying the map unsafely.
