package bootstrappers

import (
	"context"
	"database/sql"
	"go-tenancy"
	"sync"
)

type ConnectionMaker func(tenant tenancy.Tenant) (driverName string, dsn string, err error)

type DatabaseBootstrapper struct {
	makeConnection ConnectionMaker
	mu             sync.RWMutex
	connections    map[string]*sql.DB
}

func NewDatabaseBootstrapper(maker ConnectionMaker) *DatabaseBootstrapper {

	return &DatabaseBootstrapper{
		makeConnection: maker,
		connections:    make(map[string]*sql.DB),
	}
}

func (b *DatabaseBootstrapper) Bootstrap(ctx context.Context, tenant tenancy.Tenant) (context.Context, error) {

	b.mu.RLock()
	db, ok := b.connections[tenant.GetID()]
	b.mu.RUnlock()

	if !ok {
		driver, dsn, err := b.makeConnection(tenant)

		if err != nil {
			return ctx, err
		}

		db, err = sql.Open(driver, dsn)
		if err != nil {
			return ctx, err
		}

		b.mu.Lock()
		b.connections[tenant.GetID()] = db
		b.mu.Unlock()
	}

	return tenancy.WithDatabase(ctx, db), nil
}

func (b *DatabaseBootstrapper) Teardown(ctx context.Context, tenant tenancy.Tenant) error {
	return nil
}
