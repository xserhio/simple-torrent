package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/codecrafters-io/bittorrent-starter-go/pkg/bencode/decoder"
	"github.com/codecrafters-io/bittorrent-starter-go/pkg/torrent"
	"os"
	"strconv"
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
		torrentClient, err := torrent.NewClient(os.Args[2], false)

		if err != nil {
			panic(err)
		}

		announce := torrentClient.GetAnnounce()

		torrentFileLength := torrentClient.GetFileLen()

		torrentId := torrentClient.GetTorrentId()

		pieces := torrentClient.GetPiecesHash()

		pieceLength := torrentClient.GetPieceLength()

		fmt.Printf(
			"Tracker URL: %s\n"+
				"Length: %d\n"+
				"Info Hash: %s\n"+
				"Piece Length: %d\n"+
				"Pieces:\n"+
				"%s\n",
			announce,
			torrentFileLength,
			hex.EncodeToString(torrentId),
			pieceLength,
			strings.Join(pieces, "\n"),
		)

		os.Exit(0)
	} else if command == "peers" {
		torrentClient, err := torrent.NewClient(os.Args[2], true)

		if err != nil {
			panic(err)
		}

		peers := torrentClient.GetPeers()

		fmt.Println(strings.Join(peers, "\n"))
	} else if command == "handshake" {
		torrentClient, err := torrent.NewClient(os.Args[2], true)

		if err != nil {
			panic(err)
		}

		peer := os.Args[3]

		peerId, err := torrentClient.PeerHandshake(peer)

		if err != nil {
			panic(err)
		}

		fmt.Printf("Peer ID: %s\n", hex.EncodeToString(peerId))
	} else if command == "download_piece" {
		outputFile := os.Args[3]
		pieceIndexRaw := os.Args[5]

		pieceIndex, err := strconv.Atoi(pieceIndexRaw)

		if err != nil {
			panic(err)
		}

		torrentClient, err := torrent.NewClient(os.Args[4], true)

		if err != nil {
			panic(err)
		}

		piece, err := torrentClient.DownloadPiece(pieceIndex)

		if err != nil {
			panic(err)
		}

		err = os.WriteFile(outputFile, piece, 0644)
		if err != nil {
			panic(err)
		}
	} else if command == "download" {
		outputFilePath := os.Args[3]

		torrentClient, err := torrent.NewClient(os.Args[4], true)

		if err != nil {
			panic(err)
		}

		err = torrentClient.DownloadFile(outputFilePath)

		if err != nil {
			panic(err)
		}
	} else {
		fmt.Println("Unknown command: " + command)
		os.Exit(1)
	}
}
