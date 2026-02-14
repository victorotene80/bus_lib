package bus

import (
	"context"
	"sync"
	"testing"
)

type ConCmd struct{ X int }

func (ConCmd) Name() string { return "test.concurrent" }
func (ConCmd) Version() int { return 1 }

type ConRes struct{ Y int }

func TestConcurrentDispatch(t *testing.T) {
	b := NewBuilder()

	_ = RegisterCommand[ConCmd, ConRes](b, func(ctx context.Context, c ConCmd) (ConRes, error) {
		return ConRes{Y: c.X + 1}, nil
	})

	runtimeBus, err := b.Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	const goroutines = 40
	const iterations = 200

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for g := 0; g < goroutines; g++ {
		go func(base int) {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				var out ConRes
				err := DispatchCommandInto(runtimeBus, context.Background(), ConCmd{X: base + i}, &out)
				if err != nil {
					t.Errorf("dispatch err: %v", err)
					return
				}
				if out.Y != (base+i)+1 {
					t.Errorf("bad result: got %d want %d", out.Y, (base+i)+1)
					return
				}
			}
		}(g * 1000)
	}

	wg.Wait()
}
