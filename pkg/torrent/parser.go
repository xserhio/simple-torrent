package torrent

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	bencodeEncoder "github.com/codecrafters-io/bittorrent-starter-go/pkg/bencode/encoder"
)

func (c *Client) parseAnnounce() (string, bool) {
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

func (c *Client) parseTorrentId() ([]byte, bool, error) {
	encodedInfo, err := bencodeEncoder.Encode(c.info)
	if err != nil {
		return nil, false, err
	}

	hasher := sha1.New()
	hasher.Write(encodedInfo)

	hash := sha1Hash(encodedInfo)

	return hash, true, nil
}

func (c *Client) parseFileLength() (int64, bool) {
	length, ok := c.info["length"]
	if !ok {
		return 0, false
	}

	if v, ok := length.(int64); ok {
		return v, true
	}
	return 0, false
}

func (c *Client) parsePieceLength() (int, bool) {
	length, ok := c.info["piece length"]
	if !ok {
		return 0, false
	}

	if int(length.(int64)) > 0 {
		return int(length.(int64)), true
	}

	return 0, false
}

func (c *Client) parseFileLen() (int, bool) {
	length, ok := c.info["length"]

	if !ok {
		return 0, false
	}

	if int(length.(int64)) > 0 {
		return int(length.(int64)), true
	}

	return 0, false
}

func (c *Client) parsePiecesHash() ([]string, error) {
	piecesRaw, ok := c.info["pieces"]
	if !ok {
		return nil, errors.New("malformed torrent file could not find pieces")
	}

	piecesBytes := piecesRaw.([]byte)
	var piecesHash []string

	for i := 0; i < len(piecesBytes); i += 20 {
		end := i + 20
		if end > len(piecesBytes) {
			end = len(piecesBytes)
		}
		piecesHash = append(piecesHash, hex.EncodeToString(piecesBytes[i:end]))
	}

	return piecesHash, nil
}
