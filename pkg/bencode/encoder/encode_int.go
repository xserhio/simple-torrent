package encoder

import (
	"github.com/codecrafters-io/bittorrent-starter-go/pkg/bencode"
	"strconv"
)

func encodeInt64(num int64) []byte {
	strNum := strconv.FormatInt(num, 10)

	return append([]byte{bencode.IntDelimiter}, append([]byte(strNum), bencode.EndDelimiter)...)
}

func encodeInt(num int) []byte {
	strNum := strconv.Itoa(num)

	return append([]byte{bencode.IntDelimiter}, append([]byte(strNum), bencode.EndDelimiter)...)
}
