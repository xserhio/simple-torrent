package bencode

import "strconv"

func bytes2Int(value []byte) (int, bool) {
	v, err := strconv.Atoi(string(value))

	if err != nil {
		return v, false
	}

	return v, true
}

func byte2Int(value byte) (int, bool) {
	v, err := strconv.Atoi(string(value))

	if err != nil {
		return v, false
	}

	return v, true
}
