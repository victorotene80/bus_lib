package bus

import "context"

type HandlerAny func(ctx context.Context, msg any) (any, error)
type MiddlewareAny func(next HandlerAny) HandlerAny

func chain(final HandlerAny, mws []MiddlewareAny) (HandlerAny, error) {
	h := final
	for i := len(mws) - 1; i >= 0; i-- {
		if mws[i] == nil {
			return nil, ErrNilMiddleware
		}
		h = mws[i](h)
	}
	return h, nil
}
