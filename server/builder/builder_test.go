package builder

import (
	"testing"

	"github.com/bishopfox/sliver/protobuf/clientpb"
)

func TestNextBackoffGrowsAndCaps(t *testing.T) {
	current := reconnectMinBackoff
	for i := 0; i < 10; i++ {
		next := nextBackoff(current)
		if next < reconnectMinBackoff {
			t.Fatalf("backoff fell below the minimum: %s", next)
		}
		if next > reconnectMaxBackoff+reconnectMaxBackoff/5 {
			t.Fatalf("backoff exceeded cap bounds: %s", next)
		}
		if i < 3 && next <= current {
			t.Fatalf("backoff did not grow: current=%s next=%s", current, next)
		}
		current = next
	}
}

func TestStopIsIdempotent(t *testing.T) {
	b := NewBuilder(&clientpb.Builder{Name: "test"}, nil, nil, nil)
	b.Stop()
	b.Stop()
	if !b.stopped() {
		t.Fatal("builder should be stopped")
	}
}
