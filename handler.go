package main

import (
	"encoding/binary"
	"encoding/json/v2"
	"fmt"
	"math"
	"net"
)

const (
	HANDSHAKE = 0x00
	PING      = 0x01
)

type status struct {
	Version     version     `json:"version"`
	Players     players     `json:"players"`
	Description description `json:"description"`
}

type version struct {
	Name     string `json:"name"`
	Protocol int32  `json:"protocol"`
}

type players struct {
	Max    uint32   `json:"max"`
	Online uint32   `json:"online"`
	Sample []string `json:"sample"`
}

type description struct {
	Text string `json:"text"`
}

func handle(id int32, packet []byte, conn net.Conn, player *Player) (hasErr bool) {
	hasErr = true
	switch id {
	case HANDSHAKE:
		{
			switch player.State {
			case Handshaking:
				{
					offset := 0

					protoVer, _, err := readVarInt(packet, &offset)
					if handleError(conn, err) {
						return
					}
					player.ProtocolVersion = protoVer

					addrLen, _, err := readVarInt(packet, &offset)
					if handleError(conn, err) {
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
					if handleError(conn, err) {
						return
					}
					player.State = ConnectionState(int(intent))
				}
			case Status:
				{
					response := status{
						Version: version{
							Name:     "1.21.9-26.4",
							Protocol: player.ProtocolVersion,
						},
						Players: players{
							Max:    1,
							Online: 0,
							Sample: make([]string, 0),
						},
						Description: description{
							Text: "craftd",
						},
					}
					offset := 0

					payload := make([]byte, 0, 520)

					data, err := json.Marshal(&response)
					if handleError(conn, err) {
						return
					}
					if len(data) > math.MaxInt32 {
						handleError(conn, fmt.Errorf("payload too large"))
						return
					}
					// #nosec G115 -- it fits
					writeVarInt(int32(len(data)), &payload, &offset)
					payload = append(payload, data...)

					if handleError(conn, sendPacket(conn, HANDSHAKE, payload)) {
						return
					}
				}
			default:
			}
		}
	case PING:
		{
			switch player.State {
			case Status:
				{
					if handleError(conn, sendPacket(conn, PING, packet)) {
						return
					}
				}
			default:
			}
		}
	}
	return false
}
