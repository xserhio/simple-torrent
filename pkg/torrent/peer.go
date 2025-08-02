package torrent

import (
	"encoding/binary"
	"errors"
	"fmt"
	"strconv"
)

func parsePeer(peersRaw []byte) []string {
	peers := make([]string, 0, 10)

	for i := 0; i < len(peersRaw); i += 6 {
		peerRaw := peersRaw[i : i+6]
		ip := fmt.Sprintf("%d.%d.%d.%d", peerRaw[0], peerRaw[1], peerRaw[2], peerRaw[3])
		port := binary.BigEndian.Uint16(peerRaw[4:6])
		peers = append(peers, fmt.Sprintf("%s:%d", ip, port))
	}

	return peers
}

func (c *Client) PeerHandshake(peer string) ([]byte, error) {
	tcpClient := &Tcp{}

	conn, err := tcpClient.NewConn(peer, peerHandshakeMsgLen)
	if err != nil {
		return nil, fmt.Errorf("connection error %w", err)
	}

	msg, err := c.PeerHandshakeMsg()

	closeConn := func() {
		tcpClient.Close()
	}

	if err != nil {
		closeConn()
		return nil, fmt.Errorf("error generating peer handshake msg: %w", err)
	}

	err = conn.Send(msg)

	if err != nil {
		closeConn()

		return nil, fmt.Errorf("error sending peer handshake: %w", err)
	}

	res := make([]byte, peerHandshakeMsgLen)

	err = conn.ReadToBuf(res)

	if err != nil {
		return nil, fmt.Errorf("error getting peer handshake msg: %w", err)
	}

	peerId := res[peerHandshakeMsgLen-20 : peerHandshakeMsgLen]

	c.tcpClient = conn

	return peerId, err
}

func (c *Client) DiscoverPeers() error {
	announce := c.GetAnnounce()

	p := map[string]string{
		"info_hash":  string(c.torrentId),
		"port":       "6881",
		"uploaded":   "0",
		"peer_id":    c.peerId,
		"downloaded": "0",
		"left":       strconv.Itoa(c.fileLen),
		"compact":    "1",
	}

	resRaw, err := c.makeHttpReq(announce, p, GET)
	if err != nil {
		return err
	}

	res, err := c.bencodeDecoder.Decode(resRaw)

	if err != nil {
		return err
	}

	interval, ok := res.(map[string]any)["interval"]
	if !ok {
		return errors.New("invalid announce response interval is not found")
	}
	c.interval = int(interval.(int64))

	peersRaw, ok := res.(map[string]any)["peers"]
	if !ok {
		return errors.New("invalid announce response peers not found")
	}

	c.peers = parsePeer(peersRaw.([]byte))

	if len(c.peers) == 0 {
		return errors.New("invalid announce response peers list is empty")
	}

	return nil
}
