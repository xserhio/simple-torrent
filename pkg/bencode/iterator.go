package bencode

type peekableIterator struct {
	data  string
	index int
}

func newPeekableIterator(data string) *peekableIterator {
	return &peekableIterator{
		data:  data,
		index: 0,
	}
}

func (it *peekableIterator) slice(start int, end int) string {
	return it.data[start:end]
}

func (it *peekableIterator) moveIndex(offset int) int {
	it.index += offset

	return it.index
}

func (it *peekableIterator) Next() (string, bool) {
	if it.index >= len(it.data) {
		return "", false
	}

	value := string(it.data[it.index])
	it.index++

	return value, true
}

func (it *peekableIterator) Peak() (string, bool) {
	if it.index >= len(it.data) {
		return "", false
	}

	return string(it.data[it.index]), true
}
