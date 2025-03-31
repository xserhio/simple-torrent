package bencode

import "strconv"

func Bytes2Int(value []byte) (int64, bool) {
	v, err := strconv.ParseInt(string(value), 10, 64)

	if err != nil {
		return v, false
	}

	return v, true
}

func Byte2Int(value byte) (int, bool) {
	v, err := strconv.Atoi(string(value))

	if err != nil {
		return v, false
	}

	return v, true
}
