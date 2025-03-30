package bencode

import "fmt"

func parseValue(iterator *peekableIterator) (any, error) {
	str, isStr := parseStr(iterator)

	if isStr {
		return str, nil
	}

	num, intErr := parseInt(iterator)

	if intErr == nil {
		return num, nil
	}

	list, isList, err := parseList(iterator)

	if err != nil {
		return nil, err
	}

	if isList {
		return list, err
	}

	dict, isDict, err := parseDict(iterator)

	if err != nil {
		return nil, err
	}

	if isDict {
		return dict, nil
	}

	return nil, fmt.Errorf("invalid value")
}

func parseDict(iterator *peekableIterator) (interface{}, bool, error) {
	originalIndex := iterator.getIndex()

	onFailed := func() {
		iterator.setIndex(originalIndex)
	}

	v, isMore := iterator.Next()

	if v != "d" {
		onFailed()
		return nil, false, nil
	}

	if !isMore {
		onFailed()
		return nil, false, nil
	}

	dict := make(map[string]interface{})

	appendValue := func(key string) error {
		val, err := parseValue(iterator)

		if err != nil {
			return err
		}

		dict[key] = val

		return nil
	}

	for {
		str, isStr := parseStr(iterator)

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

		_, isNextInt := string2Int(next)

		if v == "i" && (isNextInt || next == "-") {
			return next, false, fmt.Errorf("dictionary key can be only string")
		} else if v == "e" {
			break
		}

		if !isMore {
			break
		}
	}

	return dict, true, nil
}
