package main

import (
	"encoding/binary"
	"net"
)

const (
	HANDSHAKE = 0x00
)

func handle(id int32, packet []byte, conn net.Conn, player *Player) {
	switch id {
	case HANDSHAKE:
		{
			switch player.State {
			case Handshaking:
				{
					offset := 0

					protoVer, _, err := readVarInt(packet, &offset)
					if err != nil {
						closeConn(conn)
						return
					}
					player.ProtocolVersion = protoVer

					addrLen, _, err := readVarInt(packet, &offset)
					if err != nil {
						closeConn(conn)
						return
					}
					player.ServerAddress = string(packet[offset : offset+int(addrLen)])
					offset += int(addrLen)

					if offset+2 > len(packet) {
						closeConn(conn)
						return
					}
					player.ServerPort = binary.BigEndian.Uint16(packet[offset : offset+2])
					offset += 2

					intent, _, err := readVarInt(packet, &offset)
					if err != nil {
						closeConn(conn)
						return
					}
					player.State = ConnectionState(int(intent))
				}
			default:
			}
		}
	}
}
