package p2p

import (
	"errors"
	"fmt"
	"net"
	"sync"
)

// TCPPeer represents the remote node over the TCP established connection
// TCPPeer == RemoteNode . This is a connected remote node, not a TCP thing.
type TCPPeer struct {
	// The underlying connection of the peer, which in this case is a TCP Connection
	net.Conn
	// dial a connection outbound ==> true
	// accept and retrieve a connection ==> false
	outbound bool
	wg       *sync.WaitGroup
}

// NewTCPPeer == NewRemoteNode
func NewTCPPeer(conn net.Conn, outbound bool) *TCPPeer {
	return &TCPPeer{
		Conn:     conn,
		outbound: outbound,
		wg:       &sync.WaitGroup{},
	}
}

func (p *TCPPeer) CloseStream() {
	p.wg.Done()
}

func (p *TCPPeer) Send(b []byte) error {
	_, err := p.Conn.Write(b)
	return err
}

// TCPTransportOpts == NodeConfig . It configures the node server — clean and obvious.
type TCPTransportOpts struct {
	ListenAddr    string
	HandshakeFunc HandshakeFunc
	Decoder       Decoder
	OnPeer        func(Peer) error
}

// TCPTransport == NodeServer It’s a server that listens and handles peers; “node” makes P2P context clearer.
type TCPTransport struct {
	TCPTransportOpts
	listener net.Listener
	rpcch    chan RPC
}

func NewTCPTransport(opts TCPTransportOpts) *TCPTransport {
	return &TCPTransport{
		TCPTransportOpts: opts,
		rpcch:            make(chan RPC, 1024),
	}
}

func (t *TCPTransport) Addr() string {
	return t.ListenAddr
}

// consume implements the transport interface(NetworkLayer)
// which will return read-only channel for reading the incomming messages
// recieved from another peer
func (t *TCPTransport) Consume() <-chan RPC { // read only chan
	return t.rpcch
}

// Close implements the Trasport interface
func (t *TCPTransport) Close() error {
	return t.listener.Close()
}

// startListening
func (t *TCPTransport) ListenAndAccept() error {
	var err error

	t.listener, err = net.Listen("tcp", t.ListenAddr)

	if err != nil {
		return err
	}
	go t.startAcceptLoop()
	fmt.Printf("peer %s, listening on port %s\n", t.ListenAddr, t.ListenAddr)
	return nil
}

// acceptIncommingConnections
func (t *TCPTransport) startAcceptLoop() {
	for {
		conn, err := t.listener.Accept()
		if errors.Is(err, net.ErrClosed) {
			return
		}

		if err != nil {
			fmt.Printf("TCP accept error: %s\n", err)
		}
		fmt.Printf("new incomming connection from peer: %+v, to peer:%s\n", conn.RemoteAddr(), conn.LocalAddr())
		// accepting so outbound == false
		go t.handleConn(conn, false)
	}

}

// Dial implements the Transport interface
func (t *TCPTransport) Dial(addr string) error {
	conn, err := net.Dial("tcp", addr)

	if err != nil {
		return err
	}
	// fmt.Println(conn)
	// outbound == true , we are dialing
	go t.handleConn(conn, true)

	return nil

}

// handlePeerConnection
func (t *TCPTransport) handleConn(conn net.Conn, outbound bool) {

	var err error

	defer func() {
		fmt.Printf("dropping peer connection: %s", conn.RemoteAddr().String())
		conn.Close()
	}()

	peer := NewTCPPeer(conn, outbound)

	if err = t.HandshakeFunc(peer); err != nil {
		return
	}

	if t.OnPeer != nil {
		if err = t.OnPeer(peer); err != nil {
			return
		}
	}

	for {
		rpc := RPC{}
		err = t.Decoder.Decode(conn, &rpc)
		if err != nil {
			return
		}

		rpc.From = conn.RemoteAddr().String()
		if rpc.Stream {
			peer.wg.Add(1)
			fmt.Printf("[%s] incomming stream, waiting...\n", conn.RemoteAddr())
			peer.wg.Wait()
			fmt.Printf("[%s] stream closed, resuming read loop\n", conn.RemoteAddr())
			continue
		}

		t.rpcch <- rpc // 🔹 Send message to FileServer.loop()

	}

}
