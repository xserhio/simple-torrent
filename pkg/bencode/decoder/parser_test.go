package decoder

import (
	"encoding/json"
	"testing"
)

func TestParser(t *testing.T) {
	testCases := []struct {
		input    string
		expected interface{}
	}{
		{
			input:    "i-3546e",
			expected: -3546,
		},
		{
			input:    "i234e",
			expected: 234,
		},
		{
			input:    "7:test123",
			expected: "test123",
		},
		{
			input:    "l5:helloi52ee",
			expected: []interface{}{"hello", 52},
		},
		{
			input:    "lli134e9:blueberryee",
			expected: []interface{}{[]interface{}{134, "blueberry"}},
		},
		{
			input:    "lli4eei5ee",
			expected: []interface{}{[]interface{}{4}, 5},
		},
		{
			input:    "le",
			expected: []interface{}{},
		},
		{
			input:    "de",
			expected: map[string]interface{}{},
		},
		{
			input:    "55:http://bittorrent-test-tracker.codecrafters.io/announce",
			expected: "http://bittorrent-test-tracker.codecrafters.io/announce",
		},
	}

	Decoder := Decoder{IsRawMode: false}

	for _, tc := range testCases {
		t.Run("Decoder test", func(t *testing.T) {
			result, err := Decoder.Decode([]byte(tc.input))
			if err != nil {
				t.Fatal(err)
			}

			expectedJSON, _ := json.Marshal(tc.expected)
			resultJSON, _ := json.Marshal(result)

			if string(expectedJSON) != string(resultJSON) {
				t.Errorf("Expected %s, but got %s", string(expectedJSON), string(resultJSON))
			}
		})
	}
}
