## Project Overview

This project implements a **decentralized peer-to-peer file storage network** where multiple peers (file servers) run on different TCP ports and connect with each other to form a resilient network.

Each peer:

- Listens on its own port for incoming connections.
- Initiates connections to bootstrap peers to join the network.
- Handles multiple incoming and outgoing streams concurrently.
- Streams file chunks between peers, writing incoming data to disk in real-time.
- Supports efficient synchronization and distribution of files across the network.

This design enables seamless, low-latency data transfer and distributed storage, making it suitable for scalable and secure file sharing in a permissioned P2P environment.

## ⚠️ Caution

This project is currently under **_active_** development. It may contain bugs, incomplete features, and areas that require further polishing and optimization.

# Distributed File Storage System

A robust decentralized **peer-to-peer file storage system** leveraging advanced blockchain and networking concepts for secure and efficient large file storage and streaming.

---

## Key Features

- **Content-Addressed Storage (CAS)**  
  Utilizes content-based addressing to ensure optimal deduplication and maintain data integrity across the network.

- **Real-Time Streaming with Security**  
  Supports seamless real-time streaming of large files over custom TCP-based transport protocols, with built-in encryption and decryption to guarantee end-to-end data confidentiality.

- **Permissioned P2P Network**  
  Implements a permissioned peer-to-peer network that handles low-level packet encoding and decoding, robust error management, and custom message parsing for reliable and secure communication.

- **Distributed File Server**  
  Provides efficient broadcasting of data chunks with buffer-based streaming, enabling low-latency transfers even for gigabyte-scale files.

---

## Technologies Used

- Golang
- Custom TCP based transport protocols
- Peer-To-Peer network architecture
- Content-addressed storage mechanisms
- Encryption/decryption for secure data transmission

---

## Getting Started

To clone and explore the project:

```bash
git clone https://github.com/ravikr88/distributed-file-storage-system
cd distributed-file-storage-system

make build
make run
```

## 📄 License

This project is licensed under the [MIT License](https://opensource.org/licenses/MIT).
