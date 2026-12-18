package dc

import (
	"context"
	"net"
	"sync"
	"testing"
	"time"
)

// TestPingConfigConcurrent ensures that sharing a PingConfig between
// concurrent Ping calls does not race on default value generation.
func TestPingConfigConcurrent(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := "adc://" + ln.Addr().String()
	_ = ln.Close()

	conf := &PingConfig{}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_, _ = Ping(ctx, addr, conf)
		})
	}
	wg.Wait()
}
