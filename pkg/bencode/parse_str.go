package bencode

import "strconv"

func parseStr(iterator *peekableIterator) (string, bool) {
	originalPosition := iterator.getIndex()

	onFailed := func() {
		iterator.setIndex(originalPosition)
	}

	strLenRaw := ""

	delimIndex := 0

	for {
		v, isMore := iterator.Next()
		_, isInt := string2Int(v)

		if !isMore {
			onFailed()
			return "", false
		}

		if v == ":" {
			delimIndex = iterator.getIndex()
			break
		}

		if !isInt {
			onFailed()
			return "", false
		}

		strLenRaw += v
	}

	strOffset, err := strconv.Atoi(strLenRaw)

	if err != nil {
		onFailed()
		return "", false
	}

	strStartIndex := iterator.getIndex()
	strEndIndex := strStartIndex + strOffset

	str, err := iterator.slice(strStartIndex, strEndIndex)

	if err != nil {
		onFailed()
		return "", false
	}

	iterator.setIndex(delimIndex)
	iterator.moveIndex(strOffset)

	return str, true
}
