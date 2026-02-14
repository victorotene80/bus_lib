package bus_test

import (
	"context"
	"fmt"

	"github.com/victorotene90/bus_lib/bus"
)

type Ping struct{ N int }

func (Ping) Name() string { return "example.ping" }
func (Ping) Version() int { return 1 }

type Pong struct{ N int }

func HandlePing(ctx context.Context, c Ping) (Pong, error) {
	return Pong{N: c.N + 1}, nil
}

func Example() {
	b := bus.NewBuilder()

	_ = bus.RegisterCommand[Ping, Pong](b, HandlePing)

	runtimeBus, err := b.Build()
	if err != nil {
		panic(err)
	}

	var out Pong
	_ = bus.DispatchCommandInto(runtimeBus, context.Background(), Ping{N: 1}, &out)

	fmt.Println(out.N)
	// Output: 2
}
