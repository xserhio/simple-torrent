package torrent

const (
	GET HttpMethod = "GET"
)

const maxRetries = 3
const bittorrentProtocolStr = "BitTorrent protocol"
const peerMsgReservedBytesStr = "\x00\x00\x00\x00\x00\x00\x00\x00"
const peerMsgLen = 68
