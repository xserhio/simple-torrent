package torrent

import (
	"time"
)

const (
	GET HttpMethod = "GET"
)

const bittorrentProtocolStr = "BitTorrent protocol"
const peerMsgReservedBytesStr = "\x00\x00\x00\x00\x00\x00\x00\x00"
const peerHandshakeMsgLen = 68
const waitMsgDeadline = 30 * time.Second
const httpMaxRetries = 5
const pieceBlockLen = 1 << 14
const bittorrentMsgPayloadOffset = 5

type MsgId = int

const (
	INTERESTED_MSG MsgId = 2
	BITFIELD_MSG   MsgId = 5
	UNCHOKE_MSG    MsgId = 1
	REQUEST_MSG    MsgId = 6
	PIECE_MSG      MsgId = 7
)
