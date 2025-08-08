package p2p

import "net"

// Peer is an interface that represents a remote node
// Peer == NodeConnection // Clear that it’s a connection to a node.
type Peer interface {
	net.Conn // interface embeddings
	Send([]byte) error
	CloseStream()
}

// Transport is anything that handles the communication between nodes in the network
// this can be of form TCP, UDP, Websockets
// Transport == NetworkLayer . Abstracts over networking — more general and intuitive name.
type Transport interface {
	Dial(string) error
	ListenAndAccept() error
	Consume() <-chan RPC
	Close() error
	Addr() string
}
