package bus

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrTimeout = errors.New("bus: handler timeout")

func RecoverMiddleware() MiddlewareAny {
	return func(next HandlerAny) HandlerAny {
		return func(ctx context.Context, msg any) (res any, err error) {
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("bus: panic recovered: %v", r)
					res = nil
				}
			}()
			return next(ctx, msg)
		}
	}
}

func TimeoutMiddleware(d time.Duration) MiddlewareAny {
	return func(next HandlerAny) HandlerAny {
		return func(ctx context.Context, msg any) (any, error) {
			if d <= 0 {
				return next(ctx, msg)
			}

			ctx2, cancel := context.WithTimeout(ctx, d)
			defer cancel()

			type result struct {
				val any
				err error
			}
			ch := make(chan result, 1)

			go func() {
				v, err := next(ctx2, msg)
				ch <- result{val: v, err: err}
			}()

			select {
			case r := <-ch:
				return r.val, r.err
			case <-ctx2.Done():
				if errors.Is(ctx2.Err(), context.DeadlineExceeded) {
					return nil, ErrTimeout
				}
				return nil, ctx2.Err()
			}
		}
	}
}
