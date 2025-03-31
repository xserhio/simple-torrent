package decoder

import (
	"fmt"
	"github.com/codecrafters-io/bittorrent-starter-go/pkg/bencode"
)

func (p *Decoder) parseInt(iterator *peekableIterator) (int64, error) {
	originalIndex := iterator.getIndex()

	onFailed := func() {
		iterator.setIndex(originalIndex)
	}

	intRaw := make([]byte, 0, 4)

	for {
		next, isMore := iterator.Next()

		if next == bencode.IntDelimiter {
			continue
		}

		if !isMore {
			onFailed()
			return 0, fmt.Errorf("invalid integer")
		}

		if next == bencode.EndDelimiter {
			integer, ok := bencode.Bytes2Int(intRaw)

			if !ok {
				onFailed()
				return 0, fmt.Errorf("invalid integer")
			}

			return integer, nil
		}

		intRaw = append(intRaw, next)
	}
}
