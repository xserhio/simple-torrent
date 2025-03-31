package decoder

import "github.com/codecrafters-io/bittorrent-starter-go/pkg/bencode"

func (p *Decoder) parseStr(iterator *peekableIterator) ([]byte, bool) {
	originalPosition := iterator.getIndex()

	onFailed := func() {
		iterator.setIndex(originalPosition)
	}

	strLenRaw := make([]byte, 0, 10)

	delimIndex := 0

	for {
		v, isMore := iterator.Next()
		_, isInt := bencode.Byte2Int(v)

		if !isMore {
			onFailed()
			return nil, false
		}

		if v == bencode.StringDelimiter {
			delimIndex = iterator.getIndex()
			break
		}

		if !isInt {
			onFailed()
			return nil, false
		}

		strLenRaw = append(strLenRaw, v)
	}

	strOffset, ok := bencode.Bytes2Int(strLenRaw)

	if !ok {
		onFailed()
		return nil, false
	}

	strStartIndex := iterator.getIndex()
	strEndIndex := strStartIndex + int(strOffset)

	str, err := iterator.slice(strStartIndex, strEndIndex)

	if err != nil {
		onFailed()
		return nil, false
	}

	iterator.setIndex(delimIndex)
	iterator.moveIndex(int(strOffset))

	return str, true
}
