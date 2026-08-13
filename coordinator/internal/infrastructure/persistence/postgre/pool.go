package postgre

import (
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	l "github.com/end1essrage/remote-bash-svc/helpers/logger"
)

// Config для пула соединений
type PoolConfig struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

// DefaultPoolConfig возвращает разумные настройки по умолчанию
func DefaultPoolConfig() PoolConfig {
	return PoolConfig{
		MaxOpenConns:    25,              // максимум открытых соединений
		MaxIdleConns:    10,              // максимум простаивающих
		ConnMaxLifetime: 5 * time.Minute, // время жизни соединения
		ConnMaxIdleTime: 2 * time.Minute, // максимальное время простоя
	}
}

func GetPoolClient(dsn string, poolConfig ...PoolConfig) *gorm.DB {
	log := l.Log("common", "infra/postgre")
	// Используем переданную конфигурацию пула или значения по умолчанию
	config := DefaultPoolConfig()
	if len(poolConfig) > 0 {
		config = poolConfig[0]
	}

	// Открываем соединение
	gormDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
		// Полезные настройки для продакшена
		PrepareStmt:            true, // кешируем подготовленные выражения
		SkipDefaultTransaction: true, // отключаем ненужные транзакции для повышения производительности
	})

	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}

	// Настраиваем пул соединений
	sqlDB, err := gormDB.DB()
	if err != nil {
		log.Fatalf("failed to get sql.DB: %v", err)
	}

	// Устанавливаем параметры пула
	sqlDB.SetMaxOpenConns(config.MaxOpenConns)
	sqlDB.SetMaxIdleConns(config.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(config.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(config.ConnMaxIdleTime)

	// Логируем состояние пула (опционально, для отладки)
	log.Debugf("connection pool configured: max_open=%d, max_idle=%d, max_lifetime=%v",
		config.MaxOpenConns, config.MaxIdleConns, config.ConnMaxLifetime)

	return gormDB
}
