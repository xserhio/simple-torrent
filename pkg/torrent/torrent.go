package torrent

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	bencoderDecoder "github.com/codecrafters-io/bittorrent-starter-go/pkg/bencode/decoder"
	bencodeEncoder "github.com/codecrafters-io/bittorrent-starter-go/pkg/bencode/encoder"
	"os"
)

type Client struct {
	torrentData interface{}
	info        map[string]any
}

func NewClient(torrentFilePath string) (*Client, error) {
	bencodeDecoder := bencoderDecoder.Decoder{IsRawMode: true}

	raw, err := os.ReadFile(torrentFilePath)

	if err != nil {
		return nil, err
	}

	b, err := bencodeDecoder.Decode(raw)

	if err != nil {
		return nil, err
	}

	info, ok := b.(map[string]any)["info"]

	if !ok {
		return nil, errors.New("malformed torrent file could not find info")
	}

	return &Client{torrentData: b, info: info.(map[string]any)}, err
}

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

func (c *Client) GetTorrentId() (string, bool, error) {
	encodedInfo, err := bencodeEncoder.Encode(c.info)

	if err != nil {
		return "", false, err
	}

	hasher := sha1.New()

	hasher.Write(encodedInfo)
	torrentId := hex.EncodeToString(hasher.Sum(nil))

	return torrentId, true, nil
}

func (c *Client) GetFileLength() (int, bool) {
	length, ok := c.info["length"]

	if !ok {
		return 0, false
	}

	switch v := length.(type) {
	case int:
		return v, true
	default:
		return 0, false
	}
}

func (c *Client) GetPieceLength() (int, bool) {
	length, ok := c.info["piece length"]

	if !ok {
		return 0, false
	}

	switch v := length.(type) {
	case int:
		return v, true
	default:
		return 0, false
	}
}

func (c *Client) GetPiecesHex() ([]string, error) {
	var piecesHex []string

	pieces, ok := c.info["pieces"]

	if !ok {
		return nil, errors.New("malformed torrent file could not find pieces")
	}

	var piecesSlice = pieces.([]byte)

	for i := 0; i < len(piecesSlice); i += 20 {
		end := i + 20
		if end > len(piecesSlice) {
			end = len(piecesSlice)
		}

		piecesHex = append(piecesHex, hex.EncodeToString(piecesSlice[i:end]))
	}

	return piecesHex, nil
}
