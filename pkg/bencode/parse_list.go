package bencode

import "fmt"

func parseList(iterator *peekableIterator) (interface{}, bool, error) {
	originalIndex := iterator.getIndex()

	onFailed := func() {
		iterator.setIndex(originalIndex)
	}

	v, isMore := iterator.Next()

	if v != "l" {
		onFailed()
		return nil, false, nil
	}

	if !isMore {
		onFailed()
		return nil, false, nil
	}

	list := make([]interface{}, 0, 15)

	appendValue := func(value interface{}) {
		list = append(list, value)
		return
	}

	for {
		str, isStr := parseStr(iterator)

		if isStr {
			appendValue(str)

			continue
		}

		v, isMore = iterator.Next()
		next, _ := iterator.Peak()

		_, isNextInt := string2Int(next)

		if v == "i" && (isNextInt || next == "-") {
			integer, err := parseInt(iterator)

			if err != nil {
				onFailed()
				return nil, false, err
			}

			appendValue(integer)
		} else if v == "l" {
			iterator.moveIndex(-1)
			sublist, isList, err := parseList(iterator)

			if err != nil {
				onFailed()
				return nil, false, err
			}

			if isList {
				appendValue(sublist)
			} else {
				onFailed()
				return nil, false, fmt.Errorf("invalid sublist")
			}
		} else if v == "e" {
			break
		}

		if !isMore {
			break
		}
	}

	return list, true, nil
}
