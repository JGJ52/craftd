package main

import (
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
	err := conn.Close()
	if err != nil {
		panic(err)
	}
}
