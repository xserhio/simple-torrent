package torrent

import (
	"crypto/rand"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
)

type PieceBlockInfo struct {
	index  int
	begin  int
	length int
}

func sha1Hash(v []byte) []byte {
	hasher := sha1.New()
	hasher.Write(v)
	return hasher.Sum(nil)
}

func bytes2Hex(v []byte) string {
	return hex.EncodeToString(v)
}

func RandBytes(length int) ([]byte, error) {
	b := make([]byte, length)

	_, err := rand.Read(b)
	if err != nil {
		return nil, err
	}

	return b, nil
}

func (c *Client) generatePeerId() (string, error) {
	randomBytes, err := RandBytes(10)

	if err != nil {
		return "", fmt.Errorf("error generating random bytes: %w", err)
	}

	return hex.EncodeToString(randomBytes), nil
}

func getPieceBlockCount(pieceLen int) int {
	return int(math.Ceil(float64(pieceLen) / float64(pieceBlockLen)))
}

func intTo32bit(v int) []byte {
	buf := make([]byte, 4)
	binary.BigEndian.PutUint32(buf, uint32(v))
	return buf
}

func bit32ToInt(v []byte) uint32 {
	return binary.BigEndian.Uint32(v)
}

func pieceBlockNum(block PieceBlock) int {
	return int(math.Ceil(float64(block.begin) / float64(pieceBlockLen)))
}

func getPieceBlock(pieceLen int, index int) PieceBlockInfo {
	begin := index * pieceBlockLen

	length := math.Min(float64(pieceBlockLen), float64(pieceLen-begin))

	return PieceBlockInfo{
		index:  index,
		begin:  begin,
		length: int(length),
	}
}

func insertBytesToByteArray(arr []byte, d []byte, start int) error {
	if (start + len(d)) > len(arr) {
		return fmt.Errorf("byte array overflow")
	}

	for i, j := 0, start; i < len(d); i, j = i+1, j+1 {
		arr[j] = d[i]
	}

	return nil
}
