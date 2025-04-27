package torrent

import (
	"errors"
	bencoderDecoder "github.com/codecrafters-io/bittorrent-starter-go/pkg/bencode/decoder"
	"os"
)

type Client struct {
	torrentData      interface{}
	info             map[string]any
	peers            []string
	torrentId        []byte
	targetFileLength int64
	peerId           string
	interval         int
	bencodeDecoder   *bencoderDecoder.Decoder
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

	c := &Client{torrentData: b, info: info.(map[string]any), bencodeDecoder: &bencodeDecoder}

	torrentId, ok, err := c.GetTorrentId()
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("malformed torrent file torrent id could not be found")
	}
	c.torrentId = torrentId

	piecesLength, ok := c.GetPieceLength()
	if !ok {
		return nil, errors.New("malformed torrent file piecesLength could not be found")
	}
	c.targetFileLength = piecesLength

	peerId, err := c.generatePeerId()
	if err != nil {
		return nil, err
	}
	c.peerId = peerId

	return c, nil
}

func (c *Client) GetPeers() []string {
	return c.peers
}
