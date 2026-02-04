# Go Tenancy

A flexible, multi-tenancy package for Go applications, inspired by Laravel's `stancl/tenancy`. This package helps you build SaaS applications where each tenant has their own data, configuration, or database context.

## Features

- **Tenant Resolution**: Automatically identify tenants from HTTP requests (e.g., Subdomains, Domains, Headers).
- **Bootstrapping**: execute logic when a tenant is identified (e.g., switch database connections).
- **Context Management**: Easily access the current tenant and their resources from the request context.
- **Middleware**: Seamless integration with standard Go `http.Handler`.

## Installation

```bash
go get github.com/longkhan786/go-tenancy
```
## Quick Start

### 1. Define Your Tenant

Implement the `tenancy.Tenant` interface or use the built-in `BasicTenant`.

```go
type MyTenant struct {
    ID   string
    Name string
}

func (t *MyTenant) GetID() string { return t.ID }
func (t *MyTenant) GetName() string { return t.Name }
func (t *MyTenant) Data() map[string]interface{} { return nil }
```

### 2. Implement a Tenant Store

You need a way to fetch tenants. Implement `tenancy.TenantStore`.

```go
type MyStore struct {}

func (s *MyStore) GetTenant(id string) (tenancy.Tenant, error) {
    // Fetch from DB, Cache, or Config
    if id == "tenant1" {
        return &MyTenant{ID: "tenant1", Name: "First Tenant"}, nil
    }
    return nil, errors.New("tenant not found")
}
```

### 3. Setup Manager and Middleware

Wire everything up in your main application.

```go
package main

import (
    "net/http"
    "go-tenancy"
    "go-tenancy/resolvers"
)

func main() {
    // 1. Setup Store
    store := &MyStore{}

    // 2. Setup Resolvers (e.g., Domain Resolver)
    // This will resolve 'tenant1.example.com' -> 'tenant1'
    domainResolver := resolvers.NewDomainResolver("example.com")

    // 3. Create Manager
    manager := tenancy.NewManager(
        store,
        []tenancy.Resolver{domainResolver},
        nil, // No bootstrappers for now
    )

    // 4. Create your handler
    myHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        tenant, _ := tenancy.FromContext(r.Context())
        w.Write([]byte("Hello " + tenant.GetName()))
    })

    // 5. Wrap with Middleware
    http.ListenAndServe(":8080", manager.Middleware(myHandler))
}
```

## Deep Dive

### Resolvers

Resolvers are responsible for identifying the tenant ID from the incoming HTTP request.

**Interface:**
```go
type Resolver interface {
    Resolve(r *http.Request) (string, error)
}
```

**Built-in Resolvers:**
- **DomainResolver**: Resolves tenants based on subdomains.
    ```go
    // If request is 'foo.app.com', resolves to 'foo'
    r := resolvers.NewDomainResolver("app.com")
    ```

### Bootstrappers

Bootstrappers run *after* a tenant is resolved but *before* your handler is executed. They are perfect for setting up environment-specific resources, like database connections.

**Interface:**
```go
type Bootstrapper interface {
    Bootstrap(ctx context.Context, tenant Tenant) (context.Context, error)
    Teardown(ctx context.Context, tenant Tenant) error
}
```

**Built-in Bootstrappers:**
- **DatabaseBootstrapper**: Manages SQL database connections for tenants.
    ```go
    // Define how to connect to a tenant's DB
    maker := func(t tenancy.Tenant) (string, string, error) {
        return "postgres", "postgres://user:pass@localhost/" + t.GetID(), nil
    }
    
    bootstrapper := bootstrappers.NewDatabaseBootstrapper(maker)
    ```

When using `DatabaseBootstrapper`, the database connection is automatically added to the context.

### Context Helpers

The package provides helper functions to retrieve tenant information from `context.Context`.

- `tenancy.FromContext(ctx)`: Returns the current `Tenant`.
- `tenancy.CurrentDatabase(ctx)`: Returns the `*sql.DB` if `DatabaseBootstrapper` was used.

### Example usage

```go
    package main

    import (
        "log"
        "net/http"

        tenancy "go-tenancy"
        "go-tenancy/bootstrappers"
        "go-tenancy/resolvers"

        _ "github.com/go-sql-driver/mysql"
    )

    type MyTenantStore struct{}

    func (s *MyTenantStore) GetTenant(id string) (tenancy.Tenant, error) {
        return &tenancy.BasicTenant{
            ID:   id,
            Name: "Tenant " + id,
            TenantData: map[string]interface{}{
                "db_name": "tenant_" + id,
            },
        }, nil
    }

    func myConnectionMaker(t tenancy.Tenant) (string, string, error) {
        dbName := t.Data()["db_name"].(string)

        dsn := "root:123456@tcp(127.0.0.1:3306)/" +
            dbName +
            "?parseTime=true&charset=utf8mb4&loc=Local"

        return "mysql", dsn, nil
    }

    func myHandler(w http.ResponseWriter, r *http.Request) {

        // you do anything here what you want to do
    }

    func main() {

        store := &MyTenantStore{}

        manager := tenancy.NewManager(
            store,
            []tenancy.Resolver{
                resolvers.NewDomainResolver("myapp.com"),
            },
            []tenancy.Bootstrapper{
                bootstrappers.NewDatabaseBootstrapper(myConnectionMaker),
            },
        )

        log.Fatal(http.ListenAndServe(
            ":8080",
            manager.Middleware(http.HandlerFunc(myHandler)),
        ))
    }

```


