package torrent

import (
	"encoding/binary"
	"encoding/hex"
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

func (c *Client) checkPiece(piece []byte, pieceIndex int) bool {
	pieceHash := sha1Hash(piece)
	etalonPieceHash := c.piecesHash[pieceIndex]

	pieceHashHex := hex.EncodeToString(pieceHash)

	if pieceHashHex != etalonPieceHash {
		return false
	}

	return true
}

func (c *Client) DownloadPiece(index int) ([]byte, error) {
	pieceLen := c.GetPieceLen(index)
	blockCount := getPieceBlockCount(pieceLen)

	pieceCount := len(c.piecesHash)

	if index >= pieceCount || index < 0 {
		return nil, errors.New("piece index out of range")
	}

	if c.tcpClient == nil {
		return nil, fmt.Errorf("no active connection")
	}

	_, err := c.ReadMsg(BITFIELD_MSG)

	if err != nil {
		return nil, err
	}

	msg := c.makeBittorrentMsg(INTERESTED_MSG, []byte{})

	err = c.tcpClient.Send(msg)

	if err != nil {
		return nil, err
	}

	_, err = c.ReadMsg(UNCHOKE_MSG)

	blocks := make([]PieceBlock, blockCount)

	for i := 0; i < blockCount; i++ {
		msg, err := c.getPieceMsg(i, index)

		if err != nil {
			return nil, err
		}

		err = c.tcpClient.Send(msg)

		if err != nil {
			return nil, err
		}

		pieceData, err := c.ReadMsg(PIECE_MSG)

		if err != nil {
			return nil, err
		}

		block := parsePieceMsg(pieceData)

		blockIndex := pieceBlockNum(block)

		blocks[blockIndex] = block
	}

	var piece []byte

	for _, block := range blocks {
		piece = append(piece, block.block...)
	}

	isPieceValid := c.checkPiece(piece, index)

	if !isPieceValid {
		return nil, errors.New("can't download piece hash integrity check failed")
	}

	return piece, err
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
