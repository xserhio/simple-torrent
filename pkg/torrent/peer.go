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

func (c *Client) PeerHandshakeMsg() ([]byte, error) {
	msg := make([]byte, peerMsgLen)

	protocolStrLen := len(bittorrentProtocolStr)

	cursor := 0

	msg[cursor] = byte(protocolStrLen)

	cursor++

	err := insertBytesToByteArray(msg, []byte(bittorrentProtocolStr), cursor)

	if err != nil {
		return nil, err
	}

	cursor += protocolStrLen

	err = insertBytesToByteArray(msg, []byte(peerMsgReservedBytesStr), cursor)

	if err != nil {
		return nil, err
	}

	cursor += len(peerMsgReservedBytesStr)

	err = insertBytesToByteArray(msg, c.torrentId, cursor)
	if err != nil {
		return nil, err
	}

	cursor += len(c.torrentId)

	randBytes, err := RandBytes(20)

	if err != nil {
		return nil, err
	}

	err = insertBytesToByteArray(msg, randBytes, cursor)
	if err != nil {
		return nil, err
	}

	return msg, nil
}

func (c *Client) PeerHandshake(peer string) ([]byte, error) {
	tcpClient := &Tcp{}

	conn, err := tcpClient.NewConn(peer, peerMsgLen)
	if err != nil {
		return nil, fmt.Errorf("connection error %w", err)
	}

	msg, err := c.PeerHandshakeMsg()

	if err != nil {
		return nil, fmt.Errorf("error generating peer handshake msg: %w", err)
	}

	res, err := conn.Send(msg)

	if err != nil {
		return nil, fmt.Errorf("error sending peer handshake: %w", err)
	}

	peerId := res[peerMsgLen-20 : peerMsgLen]

	return peerId, err
}

func (c *Client) DiscoverPeers() error {
	announce, ok := c.GetAnnounce()
	if !ok {
		return fmt.Errorf("malformed torrent file could not find announce")
	}

	p := map[string]string{
		"info_hash":  string(c.torrentId),
		"port":       "6881",
		"uploaded":   "0",
		"peer_id":    c.peerId,
		"downloaded": "0",
		"left":       strconv.FormatInt(c.targetFileLength, 10),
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

	fmt.Printf("discovered %v peers\n", c.peers)
	return nil
}
