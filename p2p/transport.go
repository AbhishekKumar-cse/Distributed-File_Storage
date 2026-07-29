package p2p

// Peer is an interface that represents a node in the network. It can be used to send and receive messages, and to identify the peer in the network.
type Peer interface {
}

// Transport is anything that handles the communication between peers (b/w nodes in network).
type transport interface {
	ListenAndAccept() error
}
