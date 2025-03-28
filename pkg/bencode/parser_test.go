package bencode

import (
	"encoding/json"
	"testing"
)

func TestParser(t *testing.T) {
	testCases := []struct {
		input    string
		expected interface{}
		isList   bool
	}{
		{
			input:    "i-3546e",
			expected: -3546,
			isList:   false,
		},
		{
			input:    "i234e",
			expected: 234,
			isList:   false,
		},
		{
			input:    "7:test123",
			isList:   false,
			expected: "test123",
		},
		{
			input:    "l5:helloi52ee",
			isList:   true,
			expected: []interface{}{"hello", 52},
		},
	}

	for _, tc := range testCases {
		t.Run("Parser test", func(t *testing.T) {
			result, err := Unmarshal(tc.input)

			if err != nil {
				t.Fatal(err)
			}

			if tc.isList {
				l1, _ := json.Marshal(tc.expected)
				l2, _ := json.Marshal(result)

				if string(l1) != string(l2) {
					t.Errorf("Expected %s, but got %s", string(l1), string(l2))
				}

				return
			}

			if result != tc.expected {
				t.Errorf("Expected %d, but got %d", tc.expected, result)
			}
		})
	}
}
