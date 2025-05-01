package torrent

import (
	"fmt"
	"io"
	"net"
)

type Tcp struct {
	conn   net.Conn
	msgLen int
}

func (t *Tcp) NewConn(addr string, msgLen int) (*Tcp, error) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("connection error %w", err)
	}

	return &Tcp{conn: conn, msgLen: msgLen}, nil
}

func (t *Tcp) ReadToBuf(buf []byte) error {
	_, err := io.ReadFull(t.conn, buf)

	return err
}

func (t *Tcp) Send(data []byte) error {
	if t.conn == nil {
		return fmt.Errorf("no active connection")
	}

	write, err := t.conn.Write(data)
	if err != nil {
		return err
	}

	if write != len(data) {
		return fmt.Errorf("wrote %d instead of %d", write, len(data))
	}

	return nil
}

func (t *Tcp) Close() error {
	if t.conn != nil {
		err := t.conn.Close()
		t.conn = nil
		return err
	}

	return nil
}
