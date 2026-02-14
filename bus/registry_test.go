package bus

import (
	"context"
	"errors"
	"testing"
)

type PingCmd struct{ N int }

func (PingCmd) Name() string { return "test.ping" }
func (PingCmd) Version() int { return 1 }

type PingQuery struct{ N int }

func (PingQuery) Name() string { return "test.pingQuery" }
func (PingQuery) Version() int { return 1 }

type Pong struct{ N int }
type Wrong struct{ X int }

func TestRegisterCommand_DuplicateFails(t *testing.T) {
	b := NewBuilder()

	err := RegisterCommand[PingCmd, Pong](b, func(ctx context.Context, c PingCmd) (Pong, error) {
		return Pong{N: c.N}, nil
	})
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}

	err = RegisterCommand[PingCmd, Pong](b, func(ctx context.Context, c PingCmd) (Pong, error) {
		return Pong{N: c.N}, nil
	})
	if err == nil {
		t.Fatalf("expected duplicate error, got nil")
	}
	if !errors.Is(err, ErrHandlerAlreadyRegistered) {
		t.Fatalf("expected ErrHandlerAlreadyRegistered, got %v", err)
	}
}

func TestRegisterQuery_DuplicateFails(t *testing.T) {
	b := NewBuilder()

	err := RegisterQuery[PingQuery, Pong](b, func(ctx context.Context, q PingQuery) (Pong, error) {
		return Pong{N: q.N}, nil
	})
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}

	err = RegisterQuery[PingQuery, Pong](b, func(ctx context.Context, q PingQuery) (Pong, error) {
		return Pong{N: q.N}, nil
	})
	if err == nil {
		t.Fatalf("expected duplicate error, got nil")
	}
	if !errors.Is(err, ErrHandlerAlreadyRegistered) {
		t.Fatalf("expected ErrHandlerAlreadyRegistered, got %v", err)
	}
}

func TestDispatchCommand_HandlerNotFound(t *testing.T) {
	b := NewBuilder()
	runtimeBus, err := b.Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	var out Pong
	err = DispatchCommandInto(runtimeBus, context.Background(), PingCmd{N: 1}, &out)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if !errors.Is(err, ErrHandlerNotFound) {
		t.Fatalf("expected ErrHandlerNotFound, got %v", err)
	}
}

func TestDispatchQuery_HandlerNotFound(t *testing.T) {
	b := NewBuilder()
	runtimeBus, err := b.Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	var out Pong
	err = DispatchQueryInto(runtimeBus, context.Background(), PingQuery{N: 1}, &out)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if !errors.Is(err, ErrHandlerNotFound) {
		t.Fatalf("expected ErrHandlerNotFound, got %v", err)
	}
}

func TestDispatchCommand_ResponseTypeMismatch(t *testing.T) {
	b := NewBuilder()

	_ = RegisterCommand[PingCmd, Pong](b, func(ctx context.Context, c PingCmd) (Pong, error) {
		return Pong{N: c.N}, nil
	})

	runtimeBus, err := b.Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	var wrong Wrong
	err = DispatchCommandInto(runtimeBus, context.Background(), PingCmd{N: 1}, &wrong)
	if err == nil {
		t.Fatalf("expected mismatch error, got nil")
	}
	if !errors.Is(err, ErrResponseTypeMismatch) {
		t.Fatalf("expected ErrResponseTypeMismatch, got %v", err)
	}
}

func TestBuilderFrozenPreventsRegister(t *testing.T) {
	b := NewBuilder()
	_, _ = b.Build()

	err := RegisterCommand[PingCmd, Pong](b, func(ctx context.Context, c PingCmd) (Pong, error) {
		return Pong{}, nil
	})
	if err == nil {
		t.Fatalf("expected ErrRegistryFrozen, got nil")
	}
	if !errors.Is(err, ErrRegistryFrozen) {
		t.Fatalf("expected ErrRegistryFrozen, got %v", err)
	}
}

func TestDispatchQuery_ResponseTypeMismatch(t *testing.T) {
	b := NewBuilder()

	_ = RegisterQuery[PingQuery, Pong](b, func(ctx context.Context, q PingQuery) (Pong, error) {
		return Pong{N: q.N}, nil
	})

	runtimeBus, err := b.Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	var wrong Wrong
	err = DispatchQueryInto(runtimeBus, context.Background(), PingQuery{N: 1}, &wrong)
	if err == nil {
		t.Fatalf("expected mismatch error, got nil")
	}
	if !errors.Is(err, ErrResponseTypeMismatch) {
		t.Fatalf("expected ErrResponseTypeMismatch, got %v", err)
	}
}

func TestDispatchCommand_Success(t *testing.T) {
	b := NewBuilder()

	_ = RegisterCommand[PingCmd, Pong](b, func(ctx context.Context, c PingCmd) (Pong, error) {
		return Pong{N: c.N + 1}, nil
	})

	runtimeBus, err := b.Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	var out Pong
	err = DispatchCommandInto(runtimeBus, context.Background(), PingCmd{N: 2}, &out)
	if err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	if out.N != 3 {
		t.Fatalf("expected 3 got %d", out.N)
	}
}

func TestDispatchQuery_Success(t *testing.T) {
	b := NewBuilder()

	_ = RegisterQuery[PingQuery, Pong](b, func(ctx context.Context, q PingQuery) (Pong, error) {
		return Pong{N: q.N + 10}, nil
	})

	runtimeBus, err := b.Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	var out Pong
	err = DispatchQueryInto(runtimeBus, context.Background(), PingQuery{N: 1}, &out)
	if err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	if out.N != 11 {
		t.Fatalf("expected 11 got %d", out.N)
	}
}
