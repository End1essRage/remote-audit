package postgre

import (
	"context"
	"errors"

	"github.com/end1essrage/remote-bash-svc/helpers/retry"
	"gorm.io/gorm"
)

const MAX_RETRIES = 3

// TODO метрика
func WithRetry(ctx context.Context, op func() error) error {
	return retry.WithRetry(ctx, MAX_RETRIES, op, isRetryableError)
}

func isRetryableError(err error) bool {
	// Not found - не ретраим
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false
	}

	// Deadlock - можно ретраить
	if errors.Is(err, gorm.ErrInvalidTransaction) {
		return true
	}

	// дубликат не ретраят
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return false
	}

	return false
}
