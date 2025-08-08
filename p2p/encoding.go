package p2p

import (
	"io"
)

// GobMessageDecoder
// type GOBDecoder struct {
// }

// func (dec GOBDecoder) Decode(r io.Reader, msg *RPC) error {
// 	return gob.NewDecoder(r).Decode(msg)
// }

// MessageDecoder
type Decoder interface {
	Decode(io.Reader, *RPC) error
}

// RawMessageDecoder
type DefaultDecoder struct{}

func (dec DefaultDecoder) Decode(r io.Reader, msg *RPC) error {

	peekBuf := make([]byte, 1)
	if _, err := r.Read(peekBuf); err != nil {
		return nil
	}

	// in case of a stream we are not decoding what is being sent over the network
	// we are just setting stream true, so we can handle that in our logic
	stream := peekBuf[0] == IncommingStream
	if stream {
		msg.Stream = true
		return nil
	}

	buf := make([]byte, 1024)
	n, err := r.Read(buf)
	if err != nil {
		return err
	}

	// fmt.Printf("🔍 [Decoder] Read %d bytes: %q\n", n, buf[:n]) // 🔹 Add this debug line
	msg.Payload = buf[:n]
	return nil
}
