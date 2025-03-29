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

func parseStr(iterator *peekableIterator) (string, bool) {
	originalPosition := iterator.getIndex()

	strLenRaw := ""

	for {
		v, isMore := iterator.Next()
		_, isInt := string2Int(v)

		if !isMore {
			iterator.setIndex(originalPosition)
			return "", false
		}

		if v == ":" {
			break
		}

		if !isInt {
			iterator.setIndex(originalPosition)
			return "", false
		}

		strLenRaw += v
	}

	strOffset, err := strconv.Atoi(strLenRaw)

	if err != nil {
		iterator.setIndex(originalPosition)
		return "", false
	}

	strStartIndex := iterator.getIndex()
	strEndIndex := strStartIndex + strOffset

	str, err := iterator.slice(strStartIndex, strEndIndex)

	if err != nil {
		iterator.setIndex(originalPosition)
		return "", false
	}

	iterator.setIndex(originalPosition)
	iterator.moveIndex(strOffset)

	return str, true
}

func Unmarshal(data string) (interface{}, error) {
	iterator := &peekableIterator{data: data}

	unmarshalledData := make([]interface{}, 0, 15)

	isList := false
	buff := make([]interface{}, 0, 5)

	listCount := 0

	appendValue := func(value interface{}) {
		if listCount > 1 {
			buff = append(buff, value)
		} else {
			unmarshalledData = append(unmarshalledData, value)
		}
	}

	for {
		str, isStr := parseStr(iterator)

		if isStr {
			if !isList && listCount == 0 {
				return str, nil
			}

			appendValue(str)

			continue
		}

		v, isMore := iterator.Next()
		next, _ := iterator.Peak()

		_, isNextInt := string2Int(next)

		if v == "i" && (isNextInt || next == "-") {
			integer, err := parseInt(iterator)

			if err != nil {
				return nil, err
			}

			if !isList && listCount == 0 {
				return integer, nil
			}

			appendValue(integer)
		} else if v == "l" && (isNextInt || next == "i" || next == "l") {
			if next == "l" {
				listCount += 2
				iterator.moveIndex(1)
			} else {
				listCount += 1
			}

			isList = true
		} else if isList && v == "e" {
			isList = false

			if len(buff) > 0 {
				unmarshalledData = append(unmarshalledData, buff)
			}

			listCount--
			buff = make([]interface{}, 0, 5)
		}

		if !isMore {
			break
		}
	}

	return unmarshalledData, nil
}
