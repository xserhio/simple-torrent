package torrent

import (
	"fmt"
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

func (t *Tcp) Send(data []byte) ([]byte, error) {
	if t.conn == nil {
		return nil, fmt.Errorf("no active connection")
	}

	write, err := t.conn.Write(data)
	if err != nil {
		return nil, err
	}

	if write != len(data) {
		return nil, fmt.Errorf("wrote %d instead of %d", write, len(data))
	}

	response := make([]byte, t.msgLen)

	_, err = t.conn.Read(response)

	if err != nil {
		return nil, fmt.Errorf("error reading %w", err)
	}

	return response, nil
}

func (t *Tcp) Close() error {
	if t.conn != nil {
		err := t.conn.Close()
		t.conn = nil
		return err
	}

	return nil
}
