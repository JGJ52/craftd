package main

import (
	"errors"
	"io"
	"net"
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

func sendPacket(conn net.Conn, packetID int32, data []byte) error {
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

	for len(packet) > 0 {
		n, err := conn.Write(packet)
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
