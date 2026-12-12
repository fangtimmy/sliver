package builder

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/rpcpb"
	"google.golang.org/grpc"
)

// fakeBuilderStream ends immediately, which is what a dropped connection looks
// like to recvEvents.
type fakeBuilderStream struct {
	grpc.ClientStream
}

func (f *fakeBuilderStream) Recv() (*clientpb.Event, error) {
	return nil, io.EOF
}

type fakeBuilderRPC struct {
	rpcpb.SliverRPCClient
	registers chan struct{}
}

func (f *fakeBuilderRPC) BuilderRegister(ctx context.Context, in *clientpb.Builder, opts ...grpc.CallOption) (rpcpb.SliverRPC_BuilderRegisterClient, error) {
	select {
	case f.registers <- struct{}{}:
	default:
	}
	return &fakeBuilderStream{}, nil
}

func TestEventLoopReconnectsAfterStreamFailure(t *testing.T) {
	oldMin, oldMax := reconnectMinBackoff, reconnectMaxBackoff
	reconnectMinBackoff = 5 * time.Millisecond
	reconnectMaxBackoff = 10 * time.Millisecond
	defer func() {
		reconnectMinBackoff, reconnectMaxBackoff = oldMin, oldMax
	}()

	rpc := &fakeBuilderRPC{registers: make(chan struct{}, 64)}
	b := NewBuilder(&clientpb.Builder{Name: "test"}, nil, rpc, nil)

	done := make(chan struct{})
	go func() {
		b.Start()
		close(done)
	}()

	for i := 0; i < 3; i++ {
		select {
		case <-rpc.registers:
		case <-time.After(3 * time.Second):
			t.Fatalf("builder did not re-register (attempt %d)", i+1)
		}
	}

	stopped := make(chan struct{})
	go func() {
		b.Stop()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-time.After(3 * time.Second):
		t.Fatal("Stop did not return")
	}
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Start did not return after Stop")
	}
}
