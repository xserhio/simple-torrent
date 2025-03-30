package decoder

type Decoder struct {
	IsRawMode bool
}

func NewParser(isRawMode bool) *Decoder {
	return &Decoder{
		IsRawMode: isRawMode,
	}
}

func (p *Decoder) SetRawMode(isRawMode bool) {
	p.IsRawMode = isRawMode
}

func (p *Decoder) Decode(data []byte) (interface{}, error) {
	iterator := &peekableIterator{data: data}

	dict, isDict, err := p.parseDict(iterator)

	if err != nil {
		return nil, err
	}

	if isDict {
		return dict, nil
	}

	list, isList, err := p.parseList(iterator)

	if err != nil {
		return nil, err
	}

	if isList {
		return list, nil
	}

	iterator.setIndex(0)

	str, isStr := p.parseStr(iterator)

	if isStr {
		if p.IsRawMode {
			return str, nil
		}

		return string(str), nil
	}

	iterator.setIndex(1)

	intVal, err := p.parseInt(iterator)

	if err != nil {
		return nil, err
	}

	return intVal, nil
}
