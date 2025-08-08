package p2p

const (
	IncomingMessage = 0x1
	IncommingStream = 0x2
)

// Message holds any arbitraty data that is being sent over the
// each transport between two nodes in the network
// RPC == Message
type RPC struct {
	From    string
	Payload []byte
	Stream  bool
}
