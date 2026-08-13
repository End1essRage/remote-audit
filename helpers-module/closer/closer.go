package closer

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/end1essrage/remote-bash-svc/helpers/logger"
)

type closeFn struct {
	name string
	fn   func(context.Context) error
}

type closer struct {
	mu    sync.Mutex
	once  sync.Once
	funcs []closeFn
}

var globalCloser = &closer{}

func Add(name string, fn func(context.Context) error) {
	globalCloser.add(name, fn)
}

func CloseAll(ctx context.Context) error {
	return globalCloser.closeAll(ctx)
}

func (c *closer) add(name string, fn func(context.Context) error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.funcs = append(c.funcs, closeFn{name, fn})
}

func (c *closer) closeAll(ctx context.Context) error {
	var err error

	c.once.Do(func() {
		c.mu.Lock()
		funcs := c.funcs
		c.funcs = nil
		c.mu.Unlock()

		if len(funcs) == 0 {
			return
		}

		l := logger.Log("closer", "closeAll")

		l.Infof("start closing, dep to close %d", len(funcs))

		var errs []error

		for i := len(funcs) - 1; i >= 0; i-- {
			f := funcs[i]
			start := time.Now()

			l.Infof("closing %s", f.name)

			ctx, cancel := context.WithTimeout(ctx, 2*time.Second) // на каждую зависимость 2 секунды
			defer cancel()

			if err := f.fn(ctx); err != nil {
				l.WithField("duration", time.Since(start)).Errorf("error via closing %s , %v", f.name, err)
				errs = append(errs, err)
			} else {
				l.WithField("duration", time.Since(start)).Infof("%s closed", f.name)
				//time
			}
		}

		err = errors.Join(errs...)
	})

	return err
}
