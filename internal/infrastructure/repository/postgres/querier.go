package postgres

import (
	"context"
	"database/sql"
)

// Querier — интерфейс, которому удовлетворяют *sqlx.DB и *sqlx.Tx,
// позволяя репозиториям работать как напрямую с БД, так и внутри транзакции
type Querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	GetContext(ctx context.Context, dest interface{}, query string, args ...any) error
	SelectContext(ctx context.Context, dest interface{}, query string, args ...any) error
}
