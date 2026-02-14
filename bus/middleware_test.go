package bus

import (
	"context"
	"testing"
)

type MWCmd struct{}

func (MWCmd) Name() string { return "test.mw" }
func (MWCmd) Version() int { return 1 }

type MWRes struct{}

func TestMiddleware_Order(t *testing.T) {
	b := NewBuilder()
	var steps []string

	mwA := func(next HandlerAny) HandlerAny {
		return func(ctx context.Context, msg any) (any, error) {
			steps = append(steps, "A.before")
			res, err := next(ctx, msg)
			steps = append(steps, "A.after")
			return res, err
		}
	}
	mwB := func(next HandlerAny) HandlerAny {
		return func(ctx context.Context, msg any) (any, error) {
			steps = append(steps, "B.before")
			res, err := next(ctx, msg)
			steps = append(steps, "B.after")
			return res, err
		}
	}

	if err := b.Use(mwA, mwB); err != nil {
		t.Fatalf("use: %v", err)
	}

	_ = RegisterCommand[MWCmd, MWRes](b, func(ctx context.Context, c MWCmd) (MWRes, error) {
		steps = append(steps, "H")
		return MWRes{}, nil
	})

	runtimeBus, err := b.Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	var out MWRes
	if err := DispatchCommandInto(runtimeBus, context.Background(), MWCmd{}, &out); err != nil {
		t.Fatalf("dispatch: %v", err)
	}

	want := []string{"A.before", "B.before", "H", "B.after", "A.after"}
	if len(steps) != len(want) {
		t.Fatalf("got %v want %v", steps, want)
	}
	for i := range want {
		if steps[i] != want[i] {
			t.Fatalf("at %d got %q want %q (full: %v)", i, steps[i], want[i], steps)
		}
	}
}
