package bencode

func (p *Parser) parseStr(iterator *peekableIterator) ([]byte, bool) {
	originalPosition := iterator.getIndex()

	onFailed := func() {
		iterator.setIndex(originalPosition)
	}

	strLenRaw := make([]byte, 0, 10)

	delimIndex := 0

	for {
		v, isMore := iterator.Next()
		_, isInt := byte2Int(v)

		if !isMore {
			onFailed()
			return nil, false
		}

		if v == StringDelimiter {
			delimIndex = iterator.getIndex()
			break
		}

		if !isInt {
			onFailed()
			return nil, false
		}

		strLenRaw = append(strLenRaw, v)
	}

	strOffset, ok := bytes2Int(strLenRaw)

	if !ok {
		onFailed()
		return nil, false
	}

	strStartIndex := iterator.getIndex()
	strEndIndex := strStartIndex + strOffset

	str, err := iterator.slice(strStartIndex, strEndIndex)

	if err != nil {
		onFailed()
		return nil, false
	}

	iterator.setIndex(delimIndex)
	iterator.moveIndex(strOffset)

	return str, true
}
