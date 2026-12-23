package cli

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

func TestAStopLetsAnUnfinishedUploadCleanUp(t *testing.T) {
	var listen net.ListenConfig
	listener, err := listen.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var running atomic.Int64
	started, isCleanedUp := make(chan struct{}), atomic.Bool{}
	server := &http.Server{
		ReadHeaderTimeout: time.Second,
		Handler: counted(&running, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			close(started)
			if _, err := io.Copy(io.Discard, r.Body); err == nil {
				t.Error("the body arrived whole")
			}
			time.Sleep(50 * time.Millisecond)
			isCleanedUp.Store(true)
		})),
	}
	go func() {
		if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			t.Errorf("serve: %v", err)
		}
	}()
	conn, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := io.WriteString(conn, "POST / HTTP/1.1\r\nHost: tracker\r\nContent-Length: 1000\r\n\r\nhalf"); err != nil {
		t.Fatal(err)
	}
	<-started
	shutDown(context.Background(), server, &running, 50*time.Millisecond)
	if !isCleanedUp.Load() {
		t.Fatal("the process would end before the upload removed its file")
	}
}
