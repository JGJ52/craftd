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

func closeConn(conn *net.Conn) {
	c := *conn
	if err := c.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
		panic(err)
	}
}

func handleError(conn *net.Conn, err error) bool {
	if err != nil {
		closeConn(conn)
		slog.Debug(err.Error())
		return true
	}
	return false
}

func verifyLen(conn *net.Conn, length int32, packet []byte, offset int) bool {
	if length < 0 || int(length) > len(packet)-offset {
		closeConn(conn)
		return true
	}
	return false
}

func readValue(packet []byte, offset *int, length int32) (read []byte) {
	read = packet[*offset:(*offset + int(length))]
	*offset += int(length)
	return
}

func writeValue(value []byte, payload *[]byte, offset *int) {
	writeVarInt(int32(len(value)), payload, offset)
	*payload = append(*payload, value...)
	*offset += len(value)
}
