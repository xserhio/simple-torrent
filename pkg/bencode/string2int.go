package bencode

import "strconv"

func string2Int(value string) (int, bool) {
	v, err := strconv.Atoi(value)

	if err != nil {
		return v, false
	}

	return v, true
}
