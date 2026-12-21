package main

import (
	"errors"
	"log/slog"
	"net"
	"os"
)

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func closeConn(conn net.Conn) {
	if err := conn.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
		panic(err)
	}
}

func handleError(conn net.Conn, err error) bool {
	if err != nil {
		closeConn(conn)
		slog.Debug(err.Error())
		return true
	}
	return false
}
