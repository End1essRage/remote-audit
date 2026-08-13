package retry

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"time"
)

const MAX_TIMEOUT = time.Minute

type ErrorRetriesExceeded struct {
	err error
}

func NewErrorRetriesExceeded(err error) *ErrorRetriesExceeded {
	return &ErrorRetriesExceeded{err: err}
}
func (e ErrorRetriesExceeded) Error() string {
	return fmt.Sprintf("превышено максимальное кол-во попыток, последняя ошибка: %v", e.err)
}

type errCheck = func(error) bool

// TODO метрика
// retries = 0 - infinite
// maxTimeout is 1 * minute
func WithRetry(ctx context.Context, retries int, op func() error, retryCheck ...errCheck) error {
	var interval = 2 * time.Second

	if retries < 0 {
		return NewErrorRetriesExceeded(errors.New("retries cant be < 0"))
	}

	if retries == 0 {
		retries = math.MaxInt
	}

	var lastErr error
	for i := 0; i < retries; i++ {
		//jitter
		jitter, err := cryptoRandInt(500)
		if err != nil {
			// Fallback к фиксированному значению при ошибке
			jitter = 250
		}

		sleep := interval + time.Duration(jitter)*time.Millisecond
		if sleep > MAX_TIMEOUT {
			sleep = MAX_TIMEOUT
		}

		if i > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(sleep):
			}
			if interval*2 > MAX_TIMEOUT {
				interval = MAX_TIMEOUT
				continue
			}
			//exponent
			interval *= 2
		}

		if err := op(); err != nil {
			// Сначала проверяем кастомную логику (она может переопределить)
			if len(retryCheck) > 0 && retryCheck[0](err) {
				lastErr = err
				continue // Кастомная логика говорит "ретрай"
			}

			// Затем базовую проверку
			if isRetryableError(err) {
				lastErr = err
				continue // Базовая логика говорит "ретрай"
			}

			return err // Никто не хочет ретраить
		}
		return nil
	}
	return NewErrorRetriesExceeded(lastErr)
}

func isRetryableError(err error) bool {
	if err == nil {
		return false
	}

	// прерывание контекста
	if errors.Is(err, context.Canceled) ||
		errors.Is(err, context.DeadlineExceeded) {
		return false
	}

	// сетевые ошибки / connection refused
	var netErr interface{ Temporary() bool }
	if errors.As(err, &netErr) && netErr.Temporary() {
		return true
	}

	return false
}

// cryptoRandInt генерирует случайное число используя crypto/rand
func cryptoRandInt(max int) (int, error) {
	if max <= 0 {
		return 0, errors.New("max must be positive")
	}

	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return 0, err
	}

	// Преобразуем байты в uint64
	val := binary.BigEndian.Uint64(buf[:])

	// Приводим к диапазону [0, max)
	return int(val % uint64(max)), nil
}
