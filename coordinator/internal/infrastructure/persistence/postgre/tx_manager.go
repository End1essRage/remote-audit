package postgre

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

type ctxKey string

const dbKey ctxKey = "tx"

var ErrCantGetDbFromContext = errors.New("error with getting db connection from context")

type TxManager interface {
	RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error
	GetDB(ctx context.Context) *gorm.DB // для случаев, когда нужно получить конкретное соединение
}

type GormTransactionManager struct {
	db *gorm.DB
}

func NewGormTransactionManager(db *gorm.DB) *GormTransactionManager {
	return &GormTransactionManager{db: db}
}

func (tm *GormTransactionManager) RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return tm.db.Transaction(func(tx *gorm.DB) error {
		// Создаем новый контекст с транзакцией
		txCtx := context.WithValue(ctx, dbKey, tx)
		return fn(txCtx)
	})
}

func (tm *GormTransactionManager) GetDB(ctx context.Context) *gorm.DB {
	tx, ok := ctx.Value(dbKey).(*gorm.DB)
	if ok {
		return tx
	}
	return tm.db // если нет транзакции, возвращаем обычное соединение
}
