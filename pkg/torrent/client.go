package torrent

import (
	"errors"
	"fmt"
	bencoderDecoder "github.com/codecrafters-io/bittorrent-starter-go/pkg/bencode/decoder"
	"os"
)

type Client struct {
	torrentData    interface{}
	info           map[string]any
	announce       string
	peers          []string
	torrentId      []byte
	fileLen        int
	pieceLen       int
	piecesHash     []string
	peerId         string
	interval       int
	bencodeDecoder *bencoderDecoder.Decoder
	tcpClient      *Tcp
}

func NewClient(torrentFilePath string, isDiscoverPeer bool) (*Client, error) {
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

	announce, ok := c.parseAnnounce()
	if !ok {
		return nil, errors.New("malformed torrent file could not find announce")
	}
	c.announce = announce

	torrentId, ok, err := c.parseTorrentId()
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("malformed torrent file torrent id could not be found")
	}
	c.torrentId = torrentId

	piecesLength, ok := c.parsePieceLength()
	if !ok {
		return nil, errors.New("malformed torrent file piecesLength could not be found")
	}
	c.pieceLen = piecesLength

	fileLen, ok := c.parseFileLen()
	if !ok {
		return nil, errors.New("malformed torrent file length could not be found")
	}
	c.fileLen = fileLen

	pieceHashes, err := c.parsePiecesHash()
	if err != nil {
		return nil, fmt.Errorf("malformed torrent file pieces hash could not be found: %v", err)
	}
	c.piecesHash = pieceHashes

	peerId, err := c.generatePeerId()
	if err != nil {
		return nil, err
	}
	c.peerId = peerId

	if !isDiscoverPeer {
		return c, nil
	}

	err = c.DiscoverPeers()

	if err != nil {
		return nil, err
	}

	return c, nil
}

func (c *Client) GetPieceLen(pieceIndex int) int {
	pieceCount := len(c.piecesHash)

	pieceLen := c.pieceLen
	fileLen := c.fileLen

	if pieceIndex == pieceCount-1 {
		pieceLen = fileLen - ((pieceCount - 1) * pieceLen)
	}

	return pieceLen
}

func (c *Client) GetPiecesHash() []string {
	return c.piecesHash
}

func (c *Client) GetPeers() []string {
	return c.peers
}

func (c *Client) GetAnnounce() string {
	return c.announce
}

func (c *Client) GetPieceLength() int {
	return c.pieceLen
}

func (c *Client) GetFileLen() int {
	return c.fileLen
}

func (c *Client) GetTorrentId() []byte {
	return c.torrentId
}
