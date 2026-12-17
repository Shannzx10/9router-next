package tunnel

import (
	"context"
	"errors"
	net "net"
	"testing"
)

// stubConn is a net.Conn whose only used method is Close.
type stubConn struct {
	net.Conn
	closed bool
}

func (s *stubConn) Close() error {
	s.closed = true
	return nil
}

func TestProbeEdge(t *testing.T) {
	orig := edgeDial
	t.Cleanup(func() { edgeDial = orig })

	t.Run("succeeds when any region answers", func(t *testing.T) {
		var tried []string
		conn := &stubConn{}
		edgeDial = func(_ context.Context, addr string) (net.Conn, error) {
			tried = append(tried, addr)
			if len(tried) == len(edgeProbeAddrs) {
				return conn, nil
			}
			return nil, errors.New("dial tcp: i/o timeout")
		}
		if err := probeEdge(context.Background()); err != nil {
			t.Fatalf("probeEdge() = %v, want nil when the last region answers", err)
		}
		if len(tried) != len(edgeProbeAddrs) {
			t.Fatalf("tried %d addresses, want %d", len(tried), len(edgeProbeAddrs))
		}
		if !conn.closed {
			t.Error("the successful connection was not closed")
		}
	})

	t.Run("fails when every region is blocked", func(t *testing.T) {
		edgeDial = func(context.Context, string) (net.Conn, error) {
			return nil, errors.New("dial tcp: i/o timeout")
		}
		if err := probeEdge(context.Background()); err == nil {
			t.Fatal("probeEdge() = nil, want an error when every region is blocked")
		}
	})
}
