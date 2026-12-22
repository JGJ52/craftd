package craftd

import (
	"encoding/binary"
	"errors"
	"io"
	"log/slog"
	"math"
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

func readValueAndSize(packet []byte, offset *int) ([]byte, error) {
	length, _, err := readVarInt(packet, offset)
	if err != nil {
		return nil, err
	}

	if length < 0 || int(length) > len(packet)-*offset {
		return nil, io.EOF
	}
	return readValue(packet, offset, length), nil
}

func writeValue(value []byte, payload *[]byte, offset *int) {
	if len(*payload)+len(value) > 2*1024*1024 {
		panic("writing too many bytes")
	}
	*payload = append(*payload, value...)
	*offset += len(value)
}

func writeValueAndSize(value []byte, payload *[]byte, offset *int) {
	if len(*payload)+len(value) > 2*1024*1024 {
		panic("writing too many bytes")
	}
	// #nosec G115 -- it fits
	writeVarInt(int32(len(value)), payload, offset)
	*payload = append(*payload, value...)
	*offset += len(value)
}

func TextNBT(s string) []byte {
	sLen := len(s)
	if sLen > math.MaxUint16 {
		panic("text too long for NBT string")
	}
	b := []byte{0x08}
	b = binary.BigEndian.AppendUint16(b, uint16(sLen))
	return append(b, s...)
}
