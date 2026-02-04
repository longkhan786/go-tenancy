package tenancy

import (
	"fmt"
	"net/http"
)

func (m *Manager) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		var tenantID string
		var err error

		for _, resolver := range m.resolvers {
			tenantID, err = resolver.Resolve(r)
			if err == nil && tenantID != "" {
				break
			}
		}

		if tenantID == "" {
			http.Error(w, "Tenant not found", http.StatusNotFound)
			return
		}

		tenant, err := m.tenantStore.GetTenant(tenantID)
		if err != nil {
			http.Error(w, fmt.Sprintf("Error fetching tenant: %v", err), http.StatusInternalServerError)
			return
		}

		ctx := r.Context()
		for _, bootstrapper := range m.bootstrappers {
			var err error
			ctx, err = bootstrapper.Bootstrap(ctx, tenant)
			if err != nil {
				http.Error(w, fmt.Sprintf("Error bootstrapping tenant: %v", err), http.StatusInternalServerError)
				return
			}
		}

		ctx = NewContext(ctx, tenant)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func NewManager(store TenantStore, resolvers []Resolver, bootstrappers []Bootstrapper) *Manager {

	return &Manager{
		resolvers:     resolvers,
		bootstrappers: bootstrappers,
		tenantStore:   store,
	}
}
