package network

import (
	"fmt"
	"net"
)

func ListenTCP(port uint16) (net.Listener, error) {
	addr := fmt.Sprintf("127.0.0.1:%v", port)
	listener, err := net.Listen("tcp", addr)
	return listener, err
}
