package tun

import (
	"context"
	"io"
	"net"
	"strconv"
	"testing"
	"time"
)

// A SOCKS listener which accepts the greeting but fails all CONNECT requests
// must never count as a working internet connection.
func TestHealthRejectsGreetingOnly(t *testing.T) {
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	go func() {
		for {
			c, e := l.Accept()
			if e != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				c.SetDeadline(time.Now().Add(time.Second))
				b := make([]byte, 3)
				if _, e := io.ReadFull(c, b); e != nil {
					return
				}
				c.Write([]byte{5, 0})
			}(c)
		}
	}()
	host, p, _ := net.SplitHostPort(l.Addr().String())
	port, _ := strconv.Atoi(p)
	if !TestUpstreamProxy(host, port).SocksReady {
		t.Fatal("mock must accept SOCKS greeting")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := CheckProxyInternet(ctx, host, port); err == nil {
		t.Fatal("dead upstream was treated as healthy")
	}
}
func TestHealthCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := CheckProxyInternet(ctx, "127.0.0.1", 10808); err == nil {
		t.Fatal("cancelled probe succeeded")
	}
}

func TestFirstHealthyDoesNotWaitForFailingEndpoint(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	slowCancelled := make(chan struct{})
	err := firstHealthy(ctx, []string{"slow", "good"}, func(ctx context.Context, target string) error {
		if target == "good" {
			return nil
		}
		<-ctx.Done()
		close(slowCancelled)
		return ctx.Err()
	})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-slowCancelled:
	case <-time.After(time.Second):
		t.Fatal("slow probe not canceled")
	}
}

func TestFirstHealthyAllFail(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := firstHealthy(ctx, []string{"a", "b"}, func(context.Context, string) error { return io.EOF }); err == nil {
		t.Fatal("accepted failed probes")
	}
}
