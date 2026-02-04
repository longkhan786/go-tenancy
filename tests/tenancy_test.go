package tests

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-tenancy"
	"go-tenancy/resolvers"
)

// MockStore implements tenancy.TenantStore
type MockStore struct {
	tenants map[string]tenancy.Tenant
}

func (s *MockStore) GetTenant(id string) (tenancy.Tenant, error) {
	if t, ok := s.tenants[id]; ok {
		return t, nil
	}
	return nil, errors.New("tenant not found")
}

func TestTenancyFlow(t *testing.T) {
	// 1. Setup Store
	store := &MockStore{
		tenants: map[string]tenancy.Tenant{
			"tenant1": &tenancy.BasicTenant{ID: "tenant1", Name: "Tenant One"},
		},
	}

	// 2. Setup Resolvers
	domainResolver := resolvers.NewDomainResolver("example.com")

	// 3. Setup Bootstrapper
	testBootstrapper := &TestBootstrapper{}

	// 4. Create Manager
	manager := tenancy.NewManager(store,
		[]tenancy.Resolver{domainResolver},
		[]tenancy.Bootstrapper{testBootstrapper},
	)

	// 5. Setup Handler
	finalHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check Tenant
		tenant, err := tenancy.FromContext(r.Context())
		if err != nil {
			t.Errorf("Expected tenant in context, got error: %v", err)
			return
		}
		if tenant.GetID() != "tenant1" {
			t.Errorf("Expected tenant1, got %s", tenant.GetID())
		}

		// Check Bootstrapper effect
		if r.Context().Value("bootstrapped") != true {
			t.Error("Bootstrapper did not run")
		}

		w.Write([]byte("Hello " + tenant.GetName()))
	})

	mh := manager.Middleware(finalHandler)

	// 6. Run Request
	req := httptest.NewRequest("GET", "http://tenant1.myapp.com/", nil)
	w := httptest.NewRecorder()

	mh.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200 OK, got %d", w.Code)
	}
	if w.Body.String() != "Hello Tenant One" {
		t.Errorf("Expected body 'Hello Tenant One', got '%s'", w.Body.String())
	}
}

type TestBootstrapper struct{}

func (b *TestBootstrapper) Bootstrap(ctx context.Context, tenant tenancy.Tenant) (context.Context, error) {
	return context.WithValue(ctx, "bootstrapped", true), nil
}

func (b *TestBootstrapper) Teardown(ctx context.Context, tenant tenancy.Tenant) error {
	return nil
}
