package main

import (
	"encoding/json"
	"fmt"
	"github.com/codecrafters-io/bittorrent-starter-go/pkg/bencode"
	"os"
)

func main() {
	command := os.Args[1]

	bencodeDecoder := bencode.Parser{IsRawMode: false}

	if command == "decode" {
		bencodedValue := os.Args[2]

		bencodeDecoder.SetRawMode(false)

		decoded, err := bencodeDecoder.Decode([]byte(bencodedValue))
		if err != nil {
			panic(err)
			return
		}

		jsonOutput, _ := json.Marshal(decoded)
		fmt.Println(string(jsonOutput))
	} else if command == "info" {
		torrentFile := os.Args[2]

		raw, err := os.ReadFile(torrentFile)

		if err != nil {
			panic(err)
		}

		bencodeDecoder.SetRawMode(true)

		b, err := bencodeDecoder.Decode(raw)

		if err != nil {
			panic(err)
		}

		announce, ok := b.(map[string]any)["announce"]

		if !ok {
			panic("could not find announce")
		}

		info, ok := b.(map[string]any)["info"]

		if !ok {
			panic("could not find info")
		}

		length, ok := info.(map[string]any)["length"]

		if !ok {
			panic("could not find length")
		}

		fmt.Printf("Tracker URL: %s\nLength: %d", string(announce.([]byte)), length)

	} else {
		fmt.Println("Unknown command: " + command)
		os.Exit(1)
	}
}
