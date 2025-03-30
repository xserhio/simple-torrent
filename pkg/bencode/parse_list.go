package bencode

import "fmt"

func (p *Parser) parseList(iterator *peekableIterator) (interface{}, bool, error) {
	originalIndex := iterator.getIndex()

	onFailed := func() {
		iterator.setIndex(originalIndex)
	}

	v, isMore := iterator.Next()

	if v != ListDelimiter {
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
		str, isStr := p.parseStr(iterator)

		if isStr {
			if p.IsRawMode {
				appendValue(str)
			} else {
				appendValue(string(str))
			}

			continue
		}

		v, isMore = iterator.Next()
		next, _ := iterator.Peak()

		_, isNextInt := byte2Int(next)

		if v == IntDelimiter && (isNextInt || next == MinusCharCode) {
			integer, err := p.parseInt(iterator)

			if err != nil {
				onFailed()
				return nil, false, err
			}

			appendValue(integer)
		} else if v == ListDelimiter {
			iterator.moveIndex(-1)
			sublist, isList, err := p.parseList(iterator)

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
		} else if v == EndDelimiter {
			break
		}

		if !isMore {
			break
		}
	}

	return list, true, nil
}
