package main

import (
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
)

func main() {

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	if len(os.Args) < 2 {
		logger.Error("Usage: go run main.go <port>")
		os.Exit(1)
	}

	port := fmt.Sprintf(":%s", os.Args[1])

	listener, err := net.Listen("tcp", port)
	if err != nil {
		logger.Error("failed to create listener", "error", err)
		os.Exit(1)
	}
	defer listener.Close()
	fmt.Printf("listening on %s\n", listener.Addr())

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("failed to accept connection", "error", err)
			continue
		}
		go handleConnection(conn, logger)
	}
}

func handleConnection(conn net.Conn, logger *slog.Logger) {
	defer conn.Close()
	logger = logger.With("remote_addr", conn.RemoteAddr())

	buffer := make([]byte, 1024)

	for {
		n, err := conn.Read(buffer)

		if n > 0 {
			wn, werr := conn.Write(buffer[:n])
			if werr != nil {
				logger.Error("Error while writing", "error", werr)
				return
			}

			logger.Info("Received data", "bytes", n)
			logger.Info("Echoed data", "bytes", wn)
		}

		if err != nil {
			if err == io.EOF {
				logger.Info("EOF reached")
			} else {
				logger.Error("Error while reading", "error", err)
			}
			return
		}
	}
}
