package tenancy

import (
	"context"
	"net/http"
)

type Tenant interface {
	GetID() string
	GetName() string
	Data() map[string]interface{}
}

type Resolver interface {
	Resolve(r *http.Request) (string, error)
}

type Bootstrapper interface {
	Bootstrap(ctx context.Context, tenant Tenant) (context.Context, error)
	Teardown(ctx context.Context, tenant Tenant) error
}

type BasicTenant struct {
	ID         string
	Name       string
	TenantData map[string]interface{}
}

func (t *BasicTenant) GetID() string {
	return t.ID
}

func (t *BasicTenant) GetName() string {
	return t.Name
}

func (t *BasicTenant) Data() map[string]interface{} {
	return t.TenantData
}

type Manager struct {
	resolvers     []Resolver
	bootstrappers []Bootstrapper
	tenantStore   TenantStore
}

type TenantStore interface {
	GetTenant(id string) (Tenant, error)
}
