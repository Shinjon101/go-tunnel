package main

import (
	"bytes"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"
)

func TestHandleConnection_EchoBytes(t *testing.T) {
	serverConn, clientConn := net.Pipe()

	defer clientConn.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	done := make(chan struct{})

	go func() {
		defer close(done)
		handleConnection(serverConn, logger)
	}()

	clientConn.SetDeadline(time.Now().Add(2 * time.Second))

	payload := []byte("hello world")

	_, err := clientConn.Write(payload)
	if err != nil {
		t.Fatalf("failed to send data: %v", err)
	}

	received := make([]byte, len(payload))

	_, err = io.ReadFull(clientConn, received)
	if err != nil {
		t.Fatalf("failed to receive echo: %v", err)
	}

	if !bytes.Equal(received, payload) {
		t.Errorf(
			"expected %q, got %q",
			payload,
			received,
		)
	}

	clientConn.Close()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("handler did not terminate")
	}
}
