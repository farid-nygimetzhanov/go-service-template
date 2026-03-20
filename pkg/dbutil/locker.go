package dbutil

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

func RunWithAdvisoryLock(
	db *sql.DB,
	lockID int64,
	timeout time.Duration,
	f func() error,
) (err error) {
	// Создаем контекст с тайм-аутом для получения lock
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// Пытаемся взять лок (блокирующая операция, но с тайм-аутом)
	_, err = db.ExecContext(ctx, "SELECT pg_advisory_lock($1)", lockID)
	if err != nil {
		// Если истек тайм-аут - lock занят
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return fmt.Errorf("lock %d is busy, skip execution", lockID)
		}
		return fmt.Errorf("failed to acquire lock: %w", err)
	}

	// Гарантированное освобождение
	defer func() {
		_, err = db.Exec("SELECT pg_advisory_unlock($1)", lockID) //nolint:noctx
		if err != nil {
			slog.Error("Failed to release lock", "error", err)
		}
	}()

	// Выполняем основную работу
	err = f()
	if err != nil {
		return err
	}

	return err
}
