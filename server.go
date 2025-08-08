package main

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"foreverstore/p2p"
	"io"
	"log"
	"strings"
	"sync"
	"time"
)

type FileServerOpts struct {
	ID                string
	EncKey            []byte
	StorageRoot       string
	PathTransformFunc PathTransformFunc
	Transport         p2p.Transport
	BootstrpNodes     []string
}

type FileServer struct {
	FileServerOpts

	peerLock sync.Mutex
	peers    map[string]p2p.Peer

	store  *Store
	quitch chan struct{}
}

func NewFileServer(opts FileServerOpts) *FileServer {
	storeOpts := StoreOpts{
		Root:              opts.StorageRoot,
		PathTransformFunc: opts.PathTransformFunc,
	}

	if len(opts.ID) == 0 {
		opts.ID = generateId()
	}
	return &FileServer{
		FileServerOpts: opts,
		store:          NewStore(storeOpts), // inject storeOpts here
		quitch:         make(chan struct{}),
		peers:          make(map[string]p2p.Peer),
	}
}

// sent over wire
type Message struct {
	From    string
	PayLoad any
}

// store a file based on key
type MessageStoreFile struct {
	ID   string
	Key  string
	Size int64
}

type MessageGetFile struct {
	ID  string
	Key string
}

func (s *FileServer) Get(key string) (io.Reader, error) {
	if s.store.Has(s.ID, key) {
		fmt.Printf("[%s] serving file (%s) from local disk\n", s.Transport.Addr(), key)
		_, r, err := s.store.Read(s.ID, key)
		return r, err
	}

	fmt.Printf("[%s] don't have file (%s) locally, fetching from network...\n", s.Transport.Addr(), key)
	msg := Message{
		PayLoad: MessageGetFile{
			ID:  s.ID,
			Key: hashKey(key),
		},
	}
	if err := s.broadcast(&msg); err != nil {
		return nil, err
	}

	time.Sleep(time.Millisecond * 500)

	for _, peer := range s.peers {
		// first read the file size so we can limit the amount of bytes we read from
		// connection, so it will not keep hanging
		var filesize int64
		binary.Read(peer, binary.LittleEndian, &filesize)
		n, err := s.store.WriteDecrypt(s.EncKey, s.ID, key, io.LimitReader(peer, filesize))
		if err != nil {
			return nil, err
		}
		fmt.Printf("[%s] received (%d) bytes over the network from (%s)", s.Transport.Addr(), n, peer.RemoteAddr())
		peer.CloseStream()
	}
	_, r, err := s.store.Read(s.ID, key)
	return r, err
}

type Payload struct {
	Key  string
	Data []byte
}

func (s *FileServer) broadcast(msg *Message) error {

	buf := new(bytes.Buffer)

	if err := gob.NewEncoder(buf).Encode(msg); err != nil {
		return err
	}
	for _, peer := range s.peers {
		peer.Send([]byte{p2p.IncomingMessage})
		if err := peer.Send(buf.Bytes()); err != nil {
			return err
		}
	}
	return nil
}

func (s *FileServer) Store(key string, r io.Reader) error {

	var (
		fileBuffer = new(bytes.Buffer)
		tee        = io.TeeReader(r, fileBuffer)
	)

	size, err := s.store.Write(s.ID, key, tee)
	if err != nil {
		return err
	}

	msg := Message{
		PayLoad: MessageStoreFile{
			ID:   s.ID,
			Key:  hashKey(key),
			Size: size + 16,
		},
	}

	if err := s.broadcast(&msg); err != nil {
		return err
	}

	time.Sleep(1000 * time.Millisecond)

	peers := []io.Writer{}
	for _, peer := range s.peers {
		peers = append(peers, peer)

	}
	mw := io.MultiWriter(peers...)
	mw.Write([]byte{p2p.IncommingStream})

	n, err := copyEncrypt(s.EncKey, fileBuffer, mw)
	if err != nil {
		return err
	}

	fmt.Printf("[%s] received and written (%d) to drisk\n", s.Transport.Addr(), n)

	return nil
}

// tracks a new peer connection, kind of register peer
func (s *FileServer) OnPeer(p p2p.Peer) error {
	s.peerLock.Lock()
	defer s.peerLock.Unlock()

	s.peers[p.RemoteAddr().String()] = p

	fmt.Printf("peer %s, connected with remote peer: %s\n", p.LocalAddr(), p.RemoteAddr())
	return nil
}

// signals the server to shut down
func (s *FileServer) Stop() {
	close(s.quitch)
}

func (s *FileServer) Start() error {
	fmt.Printf("[%s] starting fileserver ...\n", s.Transport.Addr())
	if err := s.Transport.ListenAndAccept(); err != nil {
		return err
	}

	node := strings.Split(s.FileServerOpts.StorageRoot, "_")[0]

	// on the same goroutine as the caller of Start().
	s.bootstrapNetwork(node)

	// loop() blocks the main execution of Start() until the server is shut down (e.g., through s.quitch).
	s.loop()
	return nil
}

// run the main loop for incoming RPCs and dispatches messages.
func (s *FileServer) loop() {
	defer func() {
		log.Println("file server stopped due to error or quit action")
		s.Transport.Close()
	}()

	for {
		select {
		//This line blocks the goroutine until there is an RPC message received on the channel returned by Consume()
		case rpc := <-s.Transport.Consume():
			var msg Message
			// Decode rpc.Payload (raw bytes) into Message struct
			if err := gob.NewDecoder(bytes.NewReader(rpc.Payload)).Decode(&msg); err != nil {
				fmt.Println("decoding error:", err)
			}

			// Then pass the decoded message to your handler
			if err := s.handleMessage(rpc.From, &msg); err != nil {
				fmt.Println("handleMessage error:", err)
			}

		case <-s.quitch:
			return
		}
	}
}

func (s *FileServer) handleMessage(from string, msg *Message) error {
	switch v := msg.PayLoad.(type) {
	case MessageStoreFile:
		return s.handleMessageStoreFile(from, v)
	case MessageGetFile:
		return s.handleMessageGetFile(from, v)
	}
	return nil
}

func (s *FileServer) handleMessageGetFile(from string, msg MessageGetFile) error {
	if !s.store.Has(msg.ID, msg.Key) {
		return fmt.Errorf("[%s] need to serve file (%s) doesn't exist on disk", s.Transport.Addr(), msg.Key)
	}

	fmt.Printf("[%s] serving file (%s) serving over the network\n", s.Transport.Addr(), msg.Key)

	filesize, r, err := s.store.Read(msg.ID, msg.Key)
	if err != nil {
		return err
	}

	if rc, ok := r.(io.ReadCloser); ok {
		fmt.Println("closing readCloser")
		defer rc.Close()
	}

	peer, ok := s.peers[from]
	if !ok {
		return fmt.Errorf("peer %s not in map", from)
	}

	// First send the incomming strem bytes to the peer
	// and then we can send the file size int64

	peer.Send([]byte{p2p.IncommingStream})

	binary.Write(peer, binary.LittleEndian, filesize)
	n, err := io.Copy(peer, r)
	if err != nil {
		return err
	}

	fmt.Printf("[%s] written %d, bytes over the network to %s\n", s.Transport.Addr(), n, from)

	return nil
}

func (s *FileServer) handleMessageStoreFile(from string, msg MessageStoreFile) error {

	peer, ok := s.peers[from]
	if !ok {
		return fmt.Errorf("requesting peer %s, not in peer map", from)
	}

	n, err := s.store.Write(msg.ID, msg.Key, io.LimitReader(peer, msg.Size))
	if err != nil {
		return err
	}

	fmt.Printf("[%s] written %d bytes to dist \n", s.Transport.Addr(), n)
	peer.CloseStream()
	return nil
}

// dials known peer addresses.
func (s *FileServer) bootstrapNetwork(node string) error {

	for _, addr := range s.BootstrpNodes {
		// loop doesn't even run for empty []string
		if len(addr) == 0 {
			continue
		}
		go func(addr string) {
			// fmt.Println("__", addr)
			fmt.Printf("[BOOTSTRAP] %s dialing -> %s\n", node, addr)

			if err := s.Transport.Dial(addr); err != nil {
				fmt.Println("dial error: ", err)
			}
		}(addr)
	}
	return nil
}

func init() {
	gob.Register(MessageStoreFile{})
	gob.Register(MessageGetFile{})
}
