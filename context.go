package tenancy

import (
	"context"
	"database/sql"
	"errors"
)

type contextKey string

const (
	tenantContextKey   contextKey = "tenant"
	databaseContextKey contextKey = "tenant_db"
)

var ErrTenantNotFound = errors.New("tenant not found in context")

func NewContext(ctx context.Context, tenant Tenant) context.Context {
	return context.WithValue(ctx, tenantContextKey, tenant)
}

func FromContext(ctx context.Context) (Tenant, error) {
	tenant, ok := ctx.Value(tenantContextKey).(Tenant)

	if !ok {
		return nil, ErrTenantNotFound
	}
	return tenant, nil
}

func WithDatabase(ctx context.Context, db *sql.DB) context.Context {
	return context.WithValue(ctx, databaseContextKey, db)
}

func CurrentDatabase(ctx context.Context) *sql.DB {

	db, ok := ctx.Value(databaseContextKey).(*sql.DB)
	if !ok {
		return nil
	}
	return db
}
