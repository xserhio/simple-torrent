package torrent

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
)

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
	peers := c.GetPeers()

	if len(peers) == 0 {
		return nil, errors.New("no peers found")
	}

	_, err := c.PeerHandshake(peers[0])

	if err != nil {
		return nil, fmt.Errorf("peer handshake failed: %w", err)
	}

	pieceLen := c.GetPieceLen(index)
	blockCount := getPieceBlockCount(pieceLen)

	pieceCount := len(c.piecesHash)

	if index >= pieceCount || index < 0 {
		return nil, errors.New("piece index out of range")
	}

	if c.tcpClient == nil {
		return nil, fmt.Errorf("no active connection")
	}

	_, err = c.ReadMsg(BITFIELD_MSG)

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

func (c *Client) DownloadFile(outPath string) error {
	file, err := os.OpenFile(outPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)

	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			fmt.Printf("error closing file: %s\n", err)
		}
	}(file)

	if err != nil {
		return err
	}

	pieceCount := len(c.piecesHash)

	for i := 0; i < pieceCount; i++ {
		piece, err := c.DownloadPiece(i)

		fmt.Println(piece, err, i, " downloaded")

		if err != nil {
			return err
		}

		_, err = file.Write(piece)

		if err != nil {
			return err
		}
	}

	return nil
}
