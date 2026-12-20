package main

import (
	"errors"
)

func writeVarInt(inputValue int32) (varint [5]byte, n int) {
	// #nosec G115 -- intentional
	value := uint32(inputValue)

	for {
		temp := byte(value & 0b01111111)
		value >>= 7

		if value != 0 {
			temp |= 0b10000000
		}

		varint[n] = temp
		n++

		if value == 0 {
			break
		}
	}

	return
}

func readVarInt(buffer []byte, offset *int) (result int32, remaining []byte, err error) {
	for i := *offset; i < len(buffer) && i-*offset < 5; i++ {
		readByte := buffer[i]

		value := int32(readByte & 0b01111111)
		result |= value << (7 * (i - *offset))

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
