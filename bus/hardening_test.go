package bus

import (
	"context"
	"errors"
	"testing"
	"time"
)

type SlowCmd struct{}

func (SlowCmd) Name() string { return "test.slow" }
func (SlowCmd) Version() int { return 1 }

type SlowRes struct{}

func TestTimeoutMiddleware(t *testing.T) {
	b := NewBuilder()
	_ = b.Use(TimeoutMiddleware(20 * time.Millisecond))

	_ = RegisterCommand[SlowCmd, SlowRes](b, func(ctx context.Context, c SlowCmd) (SlowRes, error) {
		time.Sleep(200 * time.Millisecond)
		return SlowRes{}, nil
	})

	runtimeBus, err := b.Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	var out SlowRes
	err = DispatchCommandInto(runtimeBus, context.Background(), SlowCmd{}, &out)

	if err == nil {
		t.Fatalf("expected timeout error, got nil")
	}
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("expected ErrTimeout, got %v", err)
	}
}
