package torrent

import (
	"crypto/rand"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	bencoderDecoder "github.com/codecrafters-io/bittorrent-starter-go/pkg/bencode/decoder"
	bencodeEncoder "github.com/codecrafters-io/bittorrent-starter-go/pkg/bencode/encoder"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"
)

type HttpMethod string

const (
	GET HttpMethod = "GET"
)

const maxRetries = 3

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

func (c *Client) generatePeerId() (string, error) {
	randomBytes := make([]byte, 10)
	_, err := rand.Read(randomBytes)
	if err != nil {
		return "", fmt.Errorf("error generating random bytes: %w", err)
	}

	return hex.EncodeToString(randomBytes), nil
}

func (c *Client) GetPeers() []string {
	return c.peers
}

func (c *Client) makeHttpReq(urlStr string, query map[string]string, method HttpMethod) ([]byte, error) {
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return nil, fmt.Errorf("error parsing URL: %w", err)
	}

	parsedURL.RawQuery = ""
	queryParams := parsedURL.Query()

	for k, v := range query {
		queryParams.Add(k, v)
	}

	parsedURL.RawQuery = queryParams.Encode()

	var lastErr error
	for attempt := 1; attempt <= maxRetries; attempt++ {
		req, err := http.NewRequest(string(method), parsedURL.String(), nil)
		if err != nil {
			return nil, fmt.Errorf("error creating HTTP request: %w", err)
		}

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("error sending HTTP request: %w", err)
			time.Sleep(time.Second * time.Duration(attempt))
			continue
		}

		defer resp.Body.Close()

		if resp.StatusCode >= 500 && resp.StatusCode < 600 {
			lastErr = fmt.Errorf("server error: %s", resp.Status)
			time.Sleep(time.Second * time.Duration(attempt))
			continue
		}

		if resp.StatusCode >= 400 {
			return nil, fmt.Errorf("error response from server: %s", resp.Status)
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("error reading response body: %w", err)
		}

		return body, nil
	}

	return nil, fmt.Errorf("failed after %d attempts: %w", maxRetries, lastErr)
}

func parsePeer(peersRaw []byte) []string {
	peers := make([]string, 0, 10)

	parsePeerAdr := func(peerRaw []byte) string {
		ip := fmt.Sprintf("%d.%d.%d.%d", peerRaw[0], peerRaw[1], peerRaw[2], peerRaw[3])
		port := binary.BigEndian.Uint16([]byte{peerRaw[4], peerRaw[5]})

		return fmt.Sprintf("%s:%d", ip, port)
	}

	for i := 0; i < len(peersRaw); i += 6 {
		peerRaw := peersRaw[i : i+6]

		peerAdr := parsePeerAdr(peerRaw)

		peers = append(peers, peerAdr)
	}

	return peers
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

	peers := parsePeer(peersRaw.([]byte))

	if len(peers) == 0 {
		return errors.New("invalid announce response peers")
	}

	c.peers = peers

	return nil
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

func (c *Client) GetTorrentId() ([]byte, bool, error) {
	encodedInfo, err := bencodeEncoder.Encode(c.info)

	if err != nil {
		return nil, false, err
	}

	hasher := sha1.New()

	hasher.Write(encodedInfo)
	torrentId := hasher.Sum(nil)

	return torrentId, true, nil
}

func (c *Client) GetFileLength() (int64, bool) {
	length, ok := c.info["length"]

	if !ok {
		return 0, false
	}

	switch v := length.(type) {
	case int64:
		return v, true
	default:
		return 0, false
	}
}

func (c *Client) GetPieceLength() (int64, bool) {
	length, ok := c.info["piece length"]

	if !ok {
		return 0, false
	}

	switch v := length.(type) {
	case int64:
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
