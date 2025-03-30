package encoder

import (
	"testing"
)

func TestParser(t *testing.T) {
	testCases := []struct {
		input    interface{}
		expected string
	}{
		{
			input:    -3546,
			expected: "i-3546e",
		},
		{
			input:    "test123",
			expected: "7:test123",
		},
		{
			input:    []interface{}{"hello", 52},
			expected: "l5:helloi52ee",
		},
		{
			input:    []interface{}{[]interface{}{134, "blueberry"}},
			expected: "lli134e9:blueberryee",
		},
		{
			input:    []interface{}{[]interface{}{4}, 5},
			expected: "lli4eei5ee",
		},
		{
			input:    []interface{}{},
			expected: "le",
		},
		{
			input:    map[string]interface{}{},
			expected: "de",
		},
		{
			input:    "http://bittorrent-test-tracker.codecrafters.io/announce",
			expected: "55:http://bittorrent-test-tracker.codecrafters.io/announce",
		},
		{
			input: map[string]interface{}{
				"person": "Alisa",
				"geo": map[string]interface{}{
					"lat": []interface{}{12, 32},
					"lon": []interface{}{34, 56},
					"meta": map[string]interface{}{
						"hash": "hjaeklfjlwer",
					},
				},
			},
			expected: "d3:geod3:latli12ei32ee3:lonli34ei56ee4:metad4:hash12:hjaeklfjlweree6:person5:Alisae",
		},
	}

	for _, tc := range testCases {
		t.Run("Decoder test", func(t *testing.T) {
			result, err := Encode(tc.input)
			if err != nil {
				t.Fatal(err)
			}

			if string(result) != tc.expected {
				t.Errorf("Expected %s, but got %s", tc.expected, string(result))
			}
		})
	}
}
