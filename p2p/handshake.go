package p2p

// HandshakeFunc is ..?
type HandshakeFunc func(Peer) error

// AcceptAllConnection
func NOPHandshakeFunc(Peer) error {
	return nil
}
