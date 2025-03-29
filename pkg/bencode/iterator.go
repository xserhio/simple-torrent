package bencode

import "fmt"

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

func (it *peekableIterator) slice(start int, end int) (string, error) {
	if end > len(it.data) {
		return "", fmt.Errorf("iterator slice invalid end value")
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
