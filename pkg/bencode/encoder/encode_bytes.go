package encoder

import (
	"github.com/codecrafters-io/bittorrent-starter-go/pkg/bencode"
	"strconv"
)

func encodeBytes(v []byte) []byte {
	byteLen := strconv.Itoa(len(v))
	byteLenBytes := []byte(byteLen)

	return append(append(byteLenBytes, bencode.StringDelimiter), v...)
}
