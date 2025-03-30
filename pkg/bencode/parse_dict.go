package bencode

import "fmt"

func (p *Parser) parseDictValue(iterator *peekableIterator) (any, error) {
	str, isStr := p.parseStr(iterator)

	if isStr {
		if p.IsRawMode {
			return str, nil
		}

		return string(str), nil
	}

	num, intErr := p.parseInt(iterator)

	if intErr == nil {
		return num, nil
	}

	list, isList, err := p.parseList(iterator)

	if err != nil {
		return nil, err
	}

	if isList {
		return list, err
	}

	dict, isDict, err := p.parseDict(iterator)

	if err != nil {
		return nil, err
	}

	if isDict {
		return dict, nil
	}

	return nil, fmt.Errorf("invalid value")
}

func (p *Parser) parseDict(iterator *peekableIterator) (interface{}, bool, error) {
	originalIndex := iterator.getIndex()

	onFailed := func() {
		iterator.setIndex(originalIndex)
	}

	v, isMore := iterator.Next()

	if v != DictDelimiter {
		onFailed()
		return nil, false, nil
	}

	if !isMore {
		onFailed()
		return nil, false, nil
	}

	dict := make(map[string]interface{})

	appendValue := func(key []byte) error {
		val, err := p.parseDictValue(iterator)

		if err != nil {
			return err
		}

		dict[string(key)] = val

		return nil
	}

	for {
		str, isStr := p.parseStr(iterator)

		if isStr {
			err := appendValue(str)

			if err != nil {
				onFailed()
				return nil, false, err
			}

			continue
		}

		v, isMore = iterator.Next()
		next, _ := iterator.Peak()

		_, isNextInt := byte2Int(next)

		if v == IntDelimiter && (isNextInt || next == MinusCharCode) {
			return next, false, fmt.Errorf("dictionary key can be only string")
		} else if v == EndDelimiter {
			break
		}

		if !isMore {
			break
		}
	}

	return dict, true, nil
}
