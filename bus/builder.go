package bus

import (
	"context"
	"fmt"
	"reflect"
	"sync"

	"github.com/victorotene90/bus_lib/message"
)

type registered struct {
	handler  HandlerAny
	respType reflect.Type
}

type Builder struct {
	mu     sync.Mutex
	frozen bool

	cmdHandlers map[message.ID]registered
	qryHandlers map[message.ID]registered
	mws         []MiddlewareAny
}

func NewBuilder() *Builder {
	return &Builder{
		cmdHandlers: make(map[message.ID]registered),
		qryHandlers: make(map[message.ID]registered),
	}
}

func (b *Builder) Use(mw ...MiddlewareAny) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.frozen {
		return ErrRegistryFrozen
	}
	for _, m := range mw {
		if m == nil {
			return ErrNilMiddleware
		}
		b.mws = append(b.mws, m)
	}
	return nil
}

func idFromCommandType[C message.Command]() (message.ID, error) {
	var ptr *C
	t := reflect.TypeOf(ptr).Elem() 

	var c C
	if t.Kind() == reflect.Ptr {
		v := reflect.New(t.Elem())
		c = v.Interface().(C)
	} else {
		v := reflect.New(t).Elem()
		c = v.Interface().(C)
	}

	id := message.OfCommand(c)
	if !id.Valid() {
		return message.ID{}, ErrInvalidMessageID
	}
	return id, nil
}

func idFromQueryType[Q message.Query]() (message.ID, error) {
	var ptr *Q
	t := reflect.TypeOf(ptr).Elem() 

	var q Q
	if t.Kind() == reflect.Ptr {
		v := reflect.New(t.Elem())
		q = v.Interface().(Q)
	} else {
		v := reflect.New(t).Elem()
		q = v.Interface().(Q)
	}

	id := message.OfQuery(q)
	if !id.Valid() {
		return message.ID{}, ErrInvalidMessageID
	}
	return id, nil
}

func RegisterCommand[C message.Command, R any](
	b *Builder,
	h func(context.Context, C) (R, error),
) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.frozen {
		return ErrRegistryFrozen
	}
	if h == nil {
		return ErrNilHandler
	}

	id, err := idFromCommandType[C]()
	if err != nil {
		return err
	}

	if _, exists := b.cmdHandlers[id]; exists {
		return fmt.Errorf("%w: %s", ErrHandlerAlreadyRegistered, id.String())
	}

	respType := reflect.TypeOf((*R)(nil)).Elem()

	wrapped := func(ctx context.Context, msg any) (any, error) {
		c, ok := msg.(C)
		if !ok {
			return nil, fmt.Errorf("bus: wrong command type for %s: got %T", id.String(), msg)
		}
		return h(ctx, c)
	}

	b.cmdHandlers[id] = registered{handler: wrapped, respType: respType}
	return nil
}

// RegisterQuery binds exactly one handler for a query type Q with response type R.
// ID is derived from Q.Name()/Q.Version() using a zero value of Q.
func RegisterQuery[Q message.Query, R any](
	b *Builder,
	h func(context.Context, Q) (R, error),
) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.frozen {
		return ErrRegistryFrozen
	}
	if h == nil {
		return ErrNilHandler
	}

	id, err := idFromQueryType[Q]()
	if err != nil {
		return err
	}

	if _, exists := b.qryHandlers[id]; exists {
		return fmt.Errorf("%w: %s", ErrHandlerAlreadyRegistered, id.String())
	}

	respType := reflect.TypeOf((*R)(nil)).Elem()

	wrapped := func(ctx context.Context, msg any) (any, error) {
		q, ok := msg.(Q)
		if !ok {
			return nil, fmt.Errorf("bus: wrong query type for %s: got %T", id.String(), msg)
		}
		return h(ctx, q)
	}

	b.qryHandlers[id] = registered{handler: wrapped, respType: respType}
	return nil
}

func (b *Builder) Build() (*Bus, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.frozen {
		return nil, ErrRegistryFrozen
	}
	b.frozen = true

	mwsCopy := append([]MiddlewareAny(nil), b.mws...)

	cmdCopy := make(map[message.ID]registered, len(b.cmdHandlers))
	for id, reg := range b.cmdHandlers {
		chained, err := chain(reg.handler, mwsCopy)
		if err != nil {
			return nil, err
		}
		cmdCopy[id] = registered{handler: chained, respType: reg.respType}
	}

	qryCopy := make(map[message.ID]registered, len(b.qryHandlers))
	for id, reg := range b.qryHandlers {
		chained, err := chain(reg.handler, mwsCopy)
		if err != nil {
			return nil, err
		}
		qryCopy[id] = registered{handler: chained, respType: reg.respType}
	}

	return &Bus{
		cmdHandlers: cmdCopy,
		qryHandlers: qryCopy,
	}, nil
}
