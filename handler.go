package main

import (
	"crypto/sha1"
	"crypto/subtle"
	"encoding/binary"
	"encoding/json/v2"
	"fmt"
	"math"
	"math/big"
	"net"

	"github.com/google/uuid"
)

const (
	HANDSHAKE     = 0x00
	PING          = 0x01
	LOGIN_SUCCESS = 0x02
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

func handle(id int32, packet []byte, conn *net.Conn, player *Player) (hasErr bool) {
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
					if handleError(conn, err) || verifyLen(conn, addrLen, packet, offset) {
						return
					}
					player.ServerAddress = string(readValue(packet, &offset, addrLen))

					if verifyLen(conn, 2, packet, offset) {
						return
					}
					player.ServerPort = binary.BigEndian.Uint16(readValue(packet, &offset, 2))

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
					writeValue(data, &payload, &offset)

					if handleError(conn, sendPacket(conn, HANDSHAKE, payload)) {
						return
					}
				}
			case Login:
				{
					offset := 0

					nameLen, _, err := readVarInt(packet, &offset)
					if handleError(conn, err) || verifyLen(conn, nameLen, packet, offset) {
						return
					}
					player.Name = string(readValue(packet, &offset, nameLen))

					if verifyLen(conn, 16, packet, offset) {
						return
					}
					player.UUID, err = uuid.FromBytes(readValue(packet, &offset, 16))
					if handleError(conn, err) {
						return
					}

					player.PrivateKey, err = generateKey()
					if handleError(conn, err) {
						return
					}

					payload := make([]byte, 0, 360)
					offset = 0

					writeVarInt(0, &payload, &offset)

					player.PublicKeyDER, err = der(player.PrivateKey)
					if handleError(conn, err) {
						return
					}
					writeValue(player.PublicKeyDER, &payload, &offset)

					player.VerifyToken, err = generateVerifyToken()
					if handleError(conn, err) {
						return
					}
					writeValue(player.VerifyToken, &payload, &offset)

					if player.ProtocolVersion >= 766 {
						payload = append(payload, byte(1))
					}

					if handleError(conn, sendPacket(conn, PING, payload)) {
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
			case Login:
				{
					offset := 0

					secretLen, _, err := readVarInt(packet, &offset)
					if handleError(conn, err) || verifyLen(conn, secretLen, packet, offset) {
						return
					}
					secretE := readValue(packet, &offset, secretLen)

					tokenLen, _, err := readVarInt(packet, &offset)
					if handleError(conn, err) || verifyLen(conn, tokenLen, packet, offset) {
						return
					}
					tokenE := readValue(packet, &offset, tokenLen)

					secret, err := decryptRSA(player.PrivateKey, secretE, 16)
					if handleError(conn, err) {
						return
					}
					token, err := decryptRSA(player.PrivateKey, tokenE, 4)
					if handleError(conn, err) {
						return
					}
					if subtle.ConstantTimeCompare(token, player.VerifyToken) != 1 {
						closeConn(conn)
						return
					}

					encryptedConn, err := newEncConn(*conn, secret)
					if handleError(conn, err) {
						return
					}

					*conn = encryptedConn

					hash := sha1.New()
					hash.Write([]byte(""))
					hash.Write(secret)
					hash.Write(player.PublicKeyDER)

					digest := hash.Sum(nil)
					n := new(big.Int).SetBytes(digest)

					if digest[0]&0x80 != 0 {
						n.Sub(n, new(big.Int).Lsh(big.NewInt(1), 160))
					}

					serverHash := n.Text(16)

					profile, err := hasJoined(player.Name, serverHash)
					if handleError(conn, err) {
						return
					}
					if profile == nil {
						closeConn(conn)
						return
					}

					player.UUID, err = uuid.Parse(profile.ID)
					if handleError(conn, err) {
						return
					}
					player.Name = profile.Name

					payload := make([]byte, 0, 360)
					offset = 0

					payload = append(payload, player.UUID[:]...)
					offset += len(player.UUID)

					writeValue([]byte(player.Name), &payload, &offset)

					writeVarInt(int32(len(profile.Properties)), &payload, &offset)

					for _, property := range profile.Properties {
						writeValue([]byte(property.Name), &payload, &offset)
						writeValue([]byte(property.Value), &payload, &offset)

						if property.Signature != "" {
							payload = append(payload, 1)
							writeValue([]byte(property.Signature), &payload, &offset)
						} else {
							payload = append(payload, 0)
						}
					}

					sessionID := uuid.New()
					payload = append(payload, sessionID[:]...)

					if handleError(conn, sendPacket(conn, LOGIN_SUCCESS, payload)) {
						return
					}
				}
			default:
			}
		}
	}
	return false
}
