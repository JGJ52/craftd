package main

import (
	"log/slog"
	"net"
)

type Config struct {
	Disconnect func(player Player) []byte
}

var config Config

func Init(conf Config) {
	config = conf
	addr := net.JoinHostPort(
		getEnv("CRAFTD_HOST", "::"),
		getEnv("CRAFTD_PORT", "25565"),
	)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		panic(err)
	}
	defer ln.Close()
	slog.Info("craftd bound on " + addr)

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}

		go listen(conn)
	}
}

func main() {
	Init(Config{
		Disconnect: func(player Player) []byte {
			return []byte{
				0x0a,
				0x08, 0x00, 0x04,
				't', 'e', 'x', 't',
				0x00, 0x08,
				'i', 't', ' ', 'w', 'o', 'r', 'k', 's',
				0x00,
			}
		},
	})
}
