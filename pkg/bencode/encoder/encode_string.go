package encoder

import (
	"github.com/codecrafters-io/bittorrent-starter-go/pkg/bencode"
	"strconv"
)

func encodeStr(str string) []byte {
	strLen := strconv.Itoa(len(str))
	strLenBytes := []byte(strLen)

	delimiter := []byte{bencode.StringDelimiter}

	return append(append(strLenBytes, delimiter...), []byte(str)...)
}
