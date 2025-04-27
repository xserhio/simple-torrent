package torrent

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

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

func insertBytesToByteArray(arr []byte, d []byte, start int) error {
	if (start + len(d)) > len(arr) {
		return fmt.Errorf("byte array overflow")
	}

	for i, j := 0, start; i < len(d); i, j = i+1, j+1 {
		arr[j] = d[i]
	}

	return nil
}
