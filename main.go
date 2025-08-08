package main

import (
	"bytes"
	"fmt"
	"foreverstore/p2p"
	"log"
	"time"
)

func makeServer(listenAddr string, nodes ...string) *FileServer {
	tcptransportopts := p2p.TCPTransportOpts{
		ListenAddr:    listenAddr,
		HandshakeFunc: p2p.NOPHandshakeFunc,
		Decoder:       p2p.DefaultDecoder{},
		// Todo onpeerfunc
	}

	tcptransport := p2p.NewTCPTransport(tcptransportopts)

	fileServerOpts := FileServerOpts{
		EncKey:            newEncryptionKey(),
		StorageRoot:       listenAddr + "_network",
		PathTransformFunc: CASPathTransformFunc,
		Transport:         tcptransport,
		BootstrpNodes:     nodes,
	}

	s := NewFileServer(fileServerOpts)
	tcptransport.OnPeer = s.OnPeer
	return s
}

func main() {
	s1 := makeServer(":3300", "")
	s2 := makeServer(":5500", ":3300")
	s3 := makeServer(":7700", ":3300", ":5500")

	go func() { log.Fatal(s1.Start()) }()
	time.Sleep(500 * time.Millisecond)

	go func() { log.Fatal(s2.Start()) }()
	time.Sleep(1 * time.Second)

	go s3.Start()
	time.Sleep(time.Second * 2)
	// select {}
	// return

	for i := range 5 {

		key := fmt.Sprintf("picture_%d.pngs", i)
		data := bytes.NewReader([]byte("my big data file here!"))
		s3.Store(key, data)
		time.Sleep(2 * time.Millisecond)

		// if err := s3.store.Delete(key); err != nil {
		// 	log.Fatal(err)
		// }

		// r, err := s3.Get(key)
		// if err != nil {
		// 	log.Fatal(err)
		// }

		// b, err := io.ReadAll(r)
		// if err != nil {
		// 	log.Fatal(err)
		// }
		// fmt.Println(string(b))
	}
}
