package boot

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jmoiron/sqlx"

	"go-service-template/internal/domain"
	postgres "go-service-template/internal/infrastructure/repository/postgres"

	commentsRepo "go-service-template/internal/infrastructure/repository/postgres/comments"
	pagesRepo "go-service-template/internal/infrastructure/repository/postgres/pages"
	postsRepo "go-service-template/internal/infrastructure/repository/postgres/posts"
)

// MainRepo агрегирует все репозитории и управляет соединением с БД
type MainRepo struct {
	db           *sqlx.DB
	postsRepo    domain.PostRepositoryInterface
	commentsRepo domain.CommentRepositoryInterface
	pagesRepo    domain.PageRepositoryInterface
}

// NewMainRepo создаёт главный репозиторий со всеми sub-репозиториями
func NewMainRepo(db *sqlx.DB) domain.MainRepositoryInterface {
	return newMainRepo(db, db)
}

func newMainRepo(db *sqlx.DB, q postgres.Querier) *MainRepo {
	return &MainRepo{
		db:           db,
		postsRepo:    postsRepo.NewRepository(q),
		commentsRepo: commentsRepo.NewRepository(q),
		pagesRepo:    pagesRepo.NewRepository(q),
	}
}

// Close закрывает соединение с БД
func (m *MainRepo) Close(ctx context.Context) error {
	slog.InfoContext(ctx, "закрытие соединения с БД...")

	err := m.db.Close()
	if err != nil {
		slog.ErrorContext(ctx, "ошибка закрытия соединения с БД", "error", err)
		return fmt.Errorf("mainRepo.Close: %w", err)
	}

	slog.InfoContext(ctx, "соединение с БД закрыто")

	return nil
}

// WithTx выполняет функцию внутри транзакции с recover от panic.
// Callback получает MainRepositoryInterface, привязанный к транзакции
func (m *MainRepo) WithTx(fn func(tx domain.MainRepositoryInterface) error) (err error) {
	tx, txErr := m.db.Beginx()
	if txErr != nil {
		return fmt.Errorf("mainRepo.WithTx begin: %w", txErr)
	}

	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback()
			err = fmt.Errorf("mainRepo.WithTx panic: %v", r)
		}
	}()

	err = fn(newMainRepo(m.db, tx))
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("mainRepo.WithTx commit: %w", err)
	}

	return nil
}

// Posts возвращает репозиторий постов
func (m *MainRepo) Posts() domain.PostRepositoryInterface {
	return m.postsRepo
}

// Comments возвращает репозиторий комментариев
func (m *MainRepo) Comments() domain.CommentRepositoryInterface {
	return m.commentsRepo
}

// Pages возвращает репозиторий страниц
func (m *MainRepo) Pages() domain.PageRepositoryInterface {
	return m.pagesRepo
}
