package bencode

import "fmt"

type peekableIterator struct {
	data  []byte
	index int
}

func newPeekableIterator(data []byte) *peekableIterator {
	return &peekableIterator{
		data:  data,
		index: 0,
	}
}

func (it *peekableIterator) slice(start int, end int) ([]byte, error) {
	if end > len(it.data) {
		return nil, fmt.Errorf("iterator slice invalid end value")
	}

	return it.data[start:end], nil
}

func (it *peekableIterator) moveIndex(offset int) int {
	it.index += offset

	return it.index
}

func (it *peekableIterator) getIndex() int {
	return it.index
}

func (it *peekableIterator) setIndex(newIndex int) {
	it.index = newIndex
}

func (it *peekableIterator) Next() (byte, bool) {
	if it.index >= len(it.data) {
		return 0, false
	}

	value := it.data[it.index]
	it.index++

	return value, true
}

func (it *peekableIterator) Peak() (byte, bool) {
	if it.index >= len(it.data) {
		return 0, false
	}

	return it.data[it.index], true
}
