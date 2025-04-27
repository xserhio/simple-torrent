package torrent

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	bencodeEncoder "github.com/codecrafters-io/bittorrent-starter-go/pkg/bencode/encoder"
)

func (c *Client) GetAnnounce() (string, bool) {
	announce, ok := c.torrentData.(map[string]any)["announce"]
	if !ok {
		return "", false
	}

	switch v := announce.(type) {
	case []byte:
		return string(v), true
	default:
		return "", false
	}
}

func (c *Client) GetTorrentId() ([]byte, bool, error) {
	encodedInfo, err := bencodeEncoder.Encode(c.info)
	if err != nil {
		return nil, false, err
	}

	hasher := sha1.New()
	hasher.Write(encodedInfo)
	return hasher.Sum(nil), true, nil
}

func (c *Client) GetFileLength() (int64, bool) {
	length, ok := c.info["length"]
	if !ok {
		return 0, false
	}

	if v, ok := length.(int64); ok {
		return v, true
	}
	return 0, false
}

func (c *Client) GetPieceLength() (int64, bool) {
	length, ok := c.info["piece length"]
	if !ok {
		return 0, false
	}

	if v, ok := length.(int64); ok {
		return v, true
	}
	return 0, false
}

func (c *Client) GetPiecesHex() ([]string, error) {
	piecesRaw, ok := c.info["pieces"]
	if !ok {
		return nil, errors.New("malformed torrent file could not find pieces")
	}

	piecesBytes := piecesRaw.([]byte)
	var piecesHex []string

	for i := 0; i < len(piecesBytes); i += 20 {
		end := i + 20
		if end > len(piecesBytes) {
			end = len(piecesBytes)
		}
		piecesHex = append(piecesHex, hex.EncodeToString(piecesBytes[i:end]))
	}

	return piecesHex, nil
}
