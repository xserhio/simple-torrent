package main

import (
	"encoding/json"
	"fmt"
	"github.com/codecrafters-io/bittorrent-starter-go/pkg/bencode/decoder"
	"github.com/codecrafters-io/bittorrent-starter-go/pkg/torrent"
	"os"
	"strings"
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
		torrentClient, err := torrent.NewClient(os.Args[2])

		if err != nil {
			panic(err)
		}

		announce, ok := torrentClient.GetAnnounce()

		if !ok {
			panic("malformed torrent file could not find announce")
		}

		torrentFileLength, ok := torrentClient.GetFileLength()

		if !ok {
			panic("malformed torrent file could not find file length")
		}

		torrentId, ok, err := torrentClient.GetTorrentId()

		if err != nil {
			panic(err)
		}

		if !ok {
			panic("malformed torrent file could not find torrent info")
		}

		pieces, err := torrentClient.GetPiecesHex()

		if err != nil {
			panic(err)
		}

		pieceLength, ok := torrentClient.GetPieceLength()

		if !ok {
			panic("malformed torrent file could not find piece length")
		}

		fmt.Printf("Tracker URL: %s\nLength: %d\nInfo Hash: %s\nPiece Length: %d\nPieces:\n%s\n", announce, torrentFileLength, torrentId, pieceLength, strings.Join(pieces, "\n"))
		os.Exit(0)
	} else {
		fmt.Println("Unknown command: " + command)
		os.Exit(1)
	}
}
