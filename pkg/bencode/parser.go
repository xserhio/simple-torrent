package bencode

func Unmarshal(data string) (interface{}, error) {
	iterator := &peekableIterator{data: data}

	dict, isDict, err := parseDict(iterator)

	if err != nil {
		return nil, err
	}

	if isDict {
		return dict, nil
	}

	list, isList, err := parseList(iterator)

	if err != nil {
		return nil, err
	}

	if isList {
		return list, nil
	}

	iterator.setIndex(0)

	str, isStr := parseStr(iterator)

	if isStr {
		return str, nil
	}

	iterator.setIndex(1)

	intVal, err := parseInt(iterator)

	if err != nil {
		return nil, err
	}

	return intVal, nil
}
