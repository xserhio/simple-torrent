package torrent

import (
	"encoding/binary"
	"errors"
	"fmt"
	"time"
)

type PieceBlock struct {
	index int
	begin int
	block []byte
}

func (c *Client) makeBittorrentMsg(msgId MsgId, payload []byte) []byte {
	msgLen := len(payload) + 1

	msg := make([]byte, 0, msgLen+4)

	msg = binary.BigEndian.AppendUint32(msg, 1)
	msg = append(msg, byte(msgId))
	msg = append(msg, payload...)

	return msg
}

func (c *Client) getPieceMsg(blockIndex int, pieceIndex int) ([]byte, error) {
	pieceLen := c.GetPieceLen(pieceIndex)

	pieceBlock := getPieceBlock(pieceLen, blockIndex)

	msgPayload := make([]byte, 0, 12)
	msgPayload = append(msgPayload, intTo32bit(pieceIndex)...)
	msgPayload = append(msgPayload, intTo32bit(pieceBlock.begin)...)
	msgPayload = append(msgPayload, intTo32bit(pieceBlock.length)...)

	msg := c.makeBittorrentMsg(REQUEST_MSG, msgPayload)

	return msg, nil
}

func (c *Client) PeerHandshakeMsg() ([]byte, error) {
	msg := make([]byte, peerHandshakeMsgLen)

	protocolStrLen := len(bittorrentProtocolStr)

	cursor := 0

	msg[cursor] = byte(protocolStrLen)

	cursor++

	err := insertBytesToByteArray(msg, []byte(bittorrentProtocolStr), cursor)

	if err != nil {
		return nil, err
	}

	cursor += protocolStrLen

	err = insertBytesToByteArray(msg, []byte(peerMsgReservedBytesStr), cursor)

	if err != nil {
		return nil, err
	}

	cursor += len(peerMsgReservedBytesStr)

	err = insertBytesToByteArray(msg, c.torrentId, cursor)
	if err != nil {
		return nil, err
	}

	cursor += len(c.torrentId)

	randBytes, err := RandBytes(20)

	if err != nil {
		return nil, err
	}

	err = insertBytesToByteArray(msg, randBytes, cursor)
	if err != nil {
		return nil, err
	}

	return msg, nil
}

func (c *Client) readMsgRaw() ([]byte, error) {
	if c.tcpClient == nil {
		return nil, fmt.Errorf("connection tcp not exist")
	}

	msgLenRaw := make([]byte, 4)

	err := c.tcpClient.ReadToBuf(msgLenRaw)

	if err != nil {
		return nil, err
	}

	msgLen := binary.BigEndian.Uint32(msgLenRaw)

	if msgLen == 0 {
		return nil, fmt.Errorf("torrent message length is 0")
	}

	msg := make([]byte, msgLen)

	err = c.tcpClient.ReadToBuf(msg)

	if err != nil {
		return nil, err
	}

	return msg, nil
}

func (c *Client) ReadMsg(msgId int) ([]byte, error) {
	startTime := time.Now()

	for {
		if time.Since(startTime) > waitMsgDeadline {
			return nil, errors.New("read message timed out")
		}

		msg, err := c.readMsgRaw()

		if err != nil {
			return nil, err
		}

		if int(msg[0]) == msgId {
			return msg, nil
		}
	}
}

func parsePieceMsg(msg []byte) PieceBlock {
	payload := msg[1:]

	index := int(bit32ToInt(payload[:4]))
	begin := int(bit32ToInt(payload[4:8]))
	block := payload[8:]

	return PieceBlock{
		index: index,
		begin: begin,
		block: block,
	}
}
