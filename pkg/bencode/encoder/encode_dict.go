package encoder

import (
	"fmt"
	"github.com/codecrafters-io/bittorrent-starter-go/pkg/bencode"
	"sort"
)

func encodeDict(d map[string]interface{}) ([]byte, error) {
	encoded := make([]byte, 0, 15)

	encoded = append(encoded, bencode.DictDelimiter)

	keys := make([]string, 0, len(d))
	for key := range d {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	for _, key := range keys {
		value := d[key]

		encKey := encodeStr(key)
		encoded = append(encoded, encKey...)

		switch v := value.(type) {
		case []byte:
			encV := encodeBytes(v)
			encoded = append(encoded, encV...)
		case string:
			encV := encodeStr(v)
			encoded = append(encoded, encV...)
		case int:
			encV := encodeInt(v)
			encoded = append(encoded, encV...)
		case int64:
			encV := encodeInt64(v)
			encoded = append(encoded, encV...)
		case []interface{}:
			encV, err := encodeList(v)

			if err != nil {
				return nil, err
			}

			encoded = append(encoded, encV...)
		case map[string]interface{}:
			encV, err := encodeDict(v)

			if err != nil {
				return nil, err
			}

			encoded = append(encoded, encV...)
		default:
			return nil, fmt.Errorf("unknown type: %v", v)
		}
	}

	encoded = append(encoded, bencode.EndDelimiter)

	return encoded, nil
}
