package main

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/codecrafters-io/bittorrent-starter-go/pkg/bencode/decoder"
	bencodeEncoder "github.com/codecrafters-io/bittorrent-starter-go/pkg/bencode/encoder"
	"os"
)

func main() {
	command := os.Args[1]

	bencodeDecoder := decoder.Decoder{IsRawMode: false}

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
		os.Exit(0)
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

		encodedInfo, err := bencodeEncoder.Encode(info)

		if err != nil {
			panic(err)
		}

		hasher := sha1.New()

		hasher.Write(encodedInfo)
		torrentId := hex.EncodeToString(hasher.Sum(nil))

		length, ok := info.(map[string]any)["length"]

		if !ok {
			panic("could not find length")
		}

		fmt.Printf("Tracker URL: %s\nLength: %d\nInfo Hash: %s\n", string(announce.([]byte)), length, torrentId)
		os.Exit(0)
	} else {
		fmt.Println("Unknown command: " + command)
		os.Exit(1)
	}
}
