package bencode

import (
	"fmt"
	"strconv"
	"strings"
)

func string2Int(value string) (int, bool) {
	v, err := strconv.Atoi(value)

	if err != nil {
		return v, false
	}

	return v, true
}

func parseInt(iterator *peekableIterator) (int, error) {
	intRaw := make([]string, 0, 4)

	for {
		next, isMore := iterator.Next()

		if !isMore {
			return 0, fmt.Errorf("invalid integer")
		}

		if next == "e" {
			integer, ok := string2Int(strings.Join(intRaw, ""))

			if !ok {
				return 0, fmt.Errorf("invalid integer")
			}

			return integer, nil
		}

		intRaw = append(intRaw, next)
	}
}

func Unmarshal(data string) (interface{}, error) {
	iterator := &peekableIterator{data: data}

	unmarshaledData := make([]interface{}, 0, 15)

	isList := false
	buff := make([]interface{}, 0, 5)

	appendValue := func(value interface{}) {
		buff = append(buff, value)
	}

	for {
		v, isMore := iterator.Next()
		next, _ := iterator.Peak()

		intVal, isInt := string2Int(v)
		_, isNextInt := string2Int(next)

		if isInt && next == ":" {
			startIndex := iterator.moveIndex(1)
			str := iterator.slice(startIndex, intVal+startIndex)

			if !isList {
				return str, nil
			}

			appendValue(str)

			iterator.moveIndex(intVal)
			continue
		} else if v == "i" && (isNextInt || next == "-") {
			integer, err := parseInt(iterator)

			if err != nil {
				return nil, err
			}

			if !isList {
				return integer, nil
			}

			appendValue(integer)
		} else if v == "l" && (isNextInt || next == "i") {
			if isList {
				return nil, fmt.Errorf("invalid list")
			}

			isList = true
		} else if isList && v == "e" {
			isList = false

			if len(unmarshaledData) == 0 {
				unmarshaledData = buff
			} else {
				unmarshaledData = append(unmarshaledData, buff)
			}
			buff = make([]interface{}, 0, 5)
		}

		if !isMore {
			break
		}
	}

	return unmarshaledData, nil
}
