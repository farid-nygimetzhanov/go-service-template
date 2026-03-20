// Package cacheutil предоставляет утилиты для кеширования справочных данных
// с защитой от cache stampede через singleflight.
//
// Основной сценарий — кеширование редко изменяемых справочников (типы документов,
// состояния, типы действий и т.д.) с автоматическим заполнением кеша при промахе.
//
// Защита от stampede: при истечении TTL только один горутин выполняет загрузку из БД,
// остальные ожидают результат первого (singleflight.Group).
//
// Пример использования:
//
//	redisClient := redis.NewClient()
//	refCache := cacheutil.NewRefCache(redisClient, 1*time.Hour)
//
//	// В репозитории:
//	func (r *repo) GetDocumentTypeByCode(ctx context.Context, code string) (*models.DocumentType, error) {
//	    key := fmt.Sprintf("document_type:code:%s", code)
//	    return cacheutil.GetOrLoad(ctx, refCache, key, func() (*models.DocumentType, error) {
//	        var dt models.DocumentType
//	        if err := r.db.Where("code = ?", code).First(&dt).Error; err != nil {
//	            return nil, err
//	        }
//	        return &dt, nil
//	    })
//	}
package cacheutil

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"golang.org/x/sync/singleflight"
)

// CacheClient интерфейс для работы с кешем (Redis, in-memory и т.д.)
type CacheClient interface {
	Set(ctx context.Context, key string, value []byte, duration time.Duration) error
	Get(ctx context.Context, key string) ([]byte, error)
}

// RefCache кеш справочных данных с защитой от cache stampede через singleflight.
// При параллельных запросах одного ключа только один горутин идёт в источник данных.
type RefCache struct {
	client CacheClient
	sf     singleflight.Group
	ttl    time.Duration
}

// NewRefCache создаёт кеш справочных данных с заданным TTL
func NewRefCache(client CacheClient, ttl time.Duration) *RefCache {
	return &RefCache{
		client: client,
		ttl:    ttl,
	}
}

// GetOrLoad получает данные из кеша или загружает через loader с защитой от stampede.
// При cache miss вызывает loader через singleflight — только один горутин выполняет загрузку,
// остальные получают тот же результат. Результат автоматически сохраняется в кеш.
// Ошибки кеша не являются фатальными — при недоступности кеша данные загружаются напрямую.
func GetOrLoad[T any](ctx context.Context, c *RefCache, key string, loader func() (T, error)) (T, error) {
	var zero T

	// Пробуем получить из кеша
	cached, err := c.client.Get(ctx, key)
	if err != nil {
		slog.WarnContext(ctx, "cacheutil: get failed, fallback to loader", "error", err, "key", key)
	}

	if cached != nil {
		var result T
		err = json.Unmarshal(cached, &result)
		if err != nil {
			slog.WarnContext(ctx, "cacheutil: unmarshal failed", "error", err, "key", key)
		}
		if err == nil {
			return result, nil
		}
	}

	// Cache miss — singleflight гарантирует один вызов loader при параллельных обращениях
	sfResult, sfErr, _ := c.sf.Do(key, func() (any, error) {
		result, loadErr := loader()
		if loadErr != nil {
			return nil, loadErr
		}

		data, marshalErr := json.Marshal(result)
		if marshalErr != nil {
			slog.WarnContext(ctx, "cacheutil: marshal failed, skip cache set", "error", marshalErr, "key", key)
			return result, nil
		}

		setErr := c.client.Set(ctx, key, data, c.ttl)
		if setErr != nil {
			slog.WarnContext(ctx, "cacheutil: set failed", "error", setErr, "key", key)
		}

		return result, nil
	})

	if sfErr != nil {
		return zero, sfErr
	}

	result, ok := sfResult.(T)
	if !ok {
		return zero, fmt.Errorf("cacheutil: unexpected type for key %s", key)
	}

	return result, nil
}
