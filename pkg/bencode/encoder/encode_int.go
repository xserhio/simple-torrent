package encoder

import (
	"github.com/codecrafters-io/bittorrent-starter-go/pkg/bencode"
	"strconv"
)

func encodeInt(num int) []byte {
	strNum := strconv.Itoa(num)

	return append([]byte{bencode.IntDelimiter}, append([]byte(strNum), bencode.EndDelimiter)...)
}
