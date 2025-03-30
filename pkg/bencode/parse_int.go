package bencode

import (
	"fmt"
)

func (p *Parser) parseInt(iterator *peekableIterator) (int, error) {
	originalIndex := iterator.getIndex()

	onFailed := func() {
		iterator.setIndex(originalIndex)
	}

	intRaw := make([]byte, 0, 4)

	for {
		next, isMore := iterator.Next()

		if next == IntDelimiter {
			continue
		}

		if !isMore {
			onFailed()
			return 0, fmt.Errorf("invalid integer")
		}

		if next == EndDelimiter {
			integer, ok := bytes2Int(intRaw)

			if !ok {
				onFailed()
				return 0, fmt.Errorf("invalid integer")
			}

			return integer, nil
		}

		intRaw = append(intRaw, next)
	}
}
