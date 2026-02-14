package bus

import (
	"context"
	"fmt"
	"reflect"

	"github.com/victorotene90/bus_lib/message"
)

type Bus struct {
	cmdHandlers map[message.ID]registered
	qryHandlers map[message.ID]registered
}

func DispatchCommandInto[C message.Command, R any](bus *Bus, ctx context.Context, cmd C, out *R) error {
	if bus == nil {
		return fmt.Errorf("bus: nil Bus")
	}
	if any(cmd) == nil {
		return ErrNilMessage
	}
	if out == nil {
		return fmt.Errorf("bus: nil out pointer")
	}

	id := message.OfCommand(cmd)
	if !id.Valid() {
		return ErrInvalidMessageID
	}

	reg, ok := bus.cmdHandlers[id]
	if !ok {
		return fmt.Errorf("%w: %s", ErrHandlerNotFound, id.String())
	}

	want := reflect.TypeOf((*R)(nil)).Elem()
	if reg.respType != want {
		return fmt.Errorf("%w: %s expects %v but got %v", ErrResponseTypeMismatch, id.String(), reg.respType, want)
	}

	resAny, err := reg.handler(ctx, cmd)
	if err != nil {
		return err
	}

	res, ok := resAny.(R)
	if !ok {
		return fmt.Errorf("%w: %s expected %v got %T", ErrResponseTypeMismatch, id.String(), want, resAny)
	}

	*out = res
	return nil
}

// DispatchQueryInto executes a query handler and writes typed response into out.
func DispatchQueryInto[Q message.Query, R any](bus *Bus, ctx context.Context, q Q, out *R) error {
	if bus == nil {
		return fmt.Errorf("bus: nil Bus")
	}
	if any(q) == nil {
		return ErrNilMessage
	}
	if out == nil {
		return fmt.Errorf("bus: nil out pointer")
	}

	id := message.OfQuery(q)
	if !id.Valid() {
		return ErrInvalidMessageID
	}

	reg, ok := bus.qryHandlers[id]
	if !ok {
		return fmt.Errorf("%w: %s", ErrHandlerNotFound, id.String())
	}

	want := reflect.TypeOf((*R)(nil)).Elem()
	if reg.respType != want {
		return fmt.Errorf("%w: %s expects %v but got %v", ErrResponseTypeMismatch, id.String(), reg.respType, want)
	}

	resAny, err := reg.handler(ctx, q)
	if err != nil {
		return err
	}

	res, ok := resAny.(R)
	if !ok {
		return fmt.Errorf("%w: %s expected %v got %T", ErrResponseTypeMismatch, id.String(), want, resAny)
	}

	*out = res
	return nil
}
