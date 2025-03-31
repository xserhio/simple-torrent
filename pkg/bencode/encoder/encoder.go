package encoder

import (
	"fmt"
)

func Encode(data any) ([]byte, error) {
	encoded := make([]byte, 0, 15)

	switch v := data.(type) {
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

	return encoded, nil
}
