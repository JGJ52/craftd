package craftd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"
)

func writeVarInt(inputValue int32, payload *[]byte, offset *int) {
	// #nosec G115 -- intentional
	value := uint32(inputValue)

	for {
		temp := byte(value & 0b01111111)
		value >>= 7

		if value != 0 {
			temp |= 0b10000000
		}

		*payload = append(*payload, temp)
		*offset++

		if value == 0 {
			break
		}
	}
}

func readVarInt(buffer []byte, offset *int) (result int32, remaining []byte, err error) {
	start := *offset

	for i := start; i < len(buffer) && i-start < 5; i++ {
		readByte := buffer[i]

		if i-start == 4 && readByte&0b11110000 != 0 {
			err = errors.New("varint too big")
			return
		}

		value := int32(readByte & 0b01111111)
		result |= value << (7 * (i - start))

		*offset++

		if (readByte & 0b10000000) == 0 {
			remaining = buffer[*offset:]
			return
		}
	}

	if *offset >= len(buffer) {
		err = errors.New("incomplete varint")
	} else {
		err = errors.New("varint too big")
	}

	return
}

func sendPacket(conn *net.Conn, packetID int32, data []byte) error {
	var payload []byte
	offset := 0

	writeVarInt(packetID, &payload, &offset)
	payload = append(payload, data...)

	if len(payload) > 2*1024*1024 {
		return errors.New("packet too large")
	}

	var packet []byte
	packetOffset := 0

	// #nosec G115 -- it fits
	writeVarInt(int32(len(payload)), &packet, &packetOffset)
	packet = append(packet, payload...)

	c := *conn
	for len(packet) > 0 {
		n, err := c.Write(packet)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		packet = packet[n:]
	}

	return nil
}

type MojangProfile struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Properties []struct {
		Name      string `json:"name"`
		Value     string `json:"value"`
		Signature string `json:"signature"`
	} `json:"properties"`
}

func hasJoined(username, serverHash string) (*MojangProfile, error) {
	params := url.Values{}
	params.Set("username", username)
	params.Set("serverId", serverHash)

	req, err := http.NewRequest(http.MethodGet, "https://sessionserver.mojang.com/session/minecraft/hasJoined?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}

	client := &http.Client{Timeout: 10 * time.Second}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("session server said %d", resp.StatusCode)
	}

	var profile MojangProfile
	if err := json.NewDecoder(resp.Body).Decode(&profile); err != nil {
		return nil, err
	}

	return &profile, nil
}
