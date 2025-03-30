package bencode

import (
	"fmt"
	"strings"
)

func parseInt(iterator *peekableIterator) (int, error) {
	originalIndex := iterator.getIndex()

	onFailed := func() {
		iterator.setIndex(originalIndex)
	}

	intRaw := make([]string, 0, 4)

	for {
		next, isMore := iterator.Next()

		if next == "i" {
			continue
		}

		if !isMore {
			onFailed()
			return 0, fmt.Errorf("invalid integer")
		}

		if next == "e" {
			integer, ok := string2Int(strings.Join(intRaw, ""))

			if !ok {
				onFailed()
				return 0, fmt.Errorf("invalid integer")
			}

			return integer, nil
		}

		intRaw = append(intRaw, next)
	}
}
