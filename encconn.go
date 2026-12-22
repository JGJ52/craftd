package craftd

import (
	"io"
	"net"
	"sync"
)

type encConn struct {
	net.Conn
	encrypt *cfb8
	decrypt *cfb8
	writeMu sync.Mutex
	readMu  sync.Mutex
}

func newEncConn(conn net.Conn, secret []byte) (*encConn, error) {
	encrypt, err := newCFB8(secret, false)
	if err != nil {
		return nil, err
	}

	decrypt, err := newCFB8(secret, true)
	if err != nil {
		return nil, err
	}

	return &encConn{
		Conn:    conn,
		encrypt: encrypt,
		decrypt: decrypt,
	}, nil
}

func (c *encConn) Read(p []byte) (int, error) {
	c.readMu.Lock()
	defer c.readMu.Unlock()

	n, err := c.Conn.Read(p)
	c.decrypt.XORKeyStream(p[:n], p[:n])

	return n, err
}

func (c *encConn) Write(p []byte) (int, error) {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	encrypted := make([]byte, len(p))
	c.encrypt.XORKeyStream(encrypted, p)

	written := 0

	for written < len(encrypted) {
		n, err := c.Conn.Write(encrypted[written:])
		written += n

		if err != nil {
			return written, err
		}
		if n == 0 {
			return written, io.ErrShortWrite
		}
	}

	return len(p), nil
}
