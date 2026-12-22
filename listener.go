package craftd

import (
	"crypto/rsa"
	"io"
	"net"

	"github.com/google/uuid"
)

type ConnectionState int

const (
	Handshaking ConnectionState = iota
	Status
	Login
	Play
	Configuration
)

type Player struct {
	State           ConnectionState
	ProtocolVersion int32
	ServerAddress   string
	ServerPort      uint16
	UUID            uuid.UUID
	Name            string
	VerifyToken     []byte
	PrivateKey      *rsa.PrivateKey
	PublicKeyDER    []byte
}

func listen(conn net.Conn) {
	player := Player{
		State: Handshaking,
	}

	for {
		var sizeBytes [5]byte

		n, err := io.ReadFull(conn, sizeBytes[:1])
		if handleError(&conn, err) {
			return
		}

		for sizeBytes[n-1]&0b10000000 != 0 && n < 5 {
			_, err = io.ReadFull(conn, sizeBytes[n:n+1])
			if handleError(&conn, err) {
				return
			}
			n++
		}

		offset := 0
		size, _, err := readVarInt(sizeBytes[:n], &offset)
		if handleError(&conn, err) || size < 0 || size > 2*1024*1024 {
			return
		}

		packet := make([]byte, int(size))
		_, err = io.ReadFull(conn, packet)
		if handleError(&conn, err) {
			return
		}

		offset = 0
		id, _, err := readVarInt(packet, &offset)
		if handleError(&conn, err) {
			return
		}

		if handle(id, packet[offset:], &conn, &player) {
			return
		}
	}
}
