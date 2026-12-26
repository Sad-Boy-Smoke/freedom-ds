package network

import (
	"fmt"
	"log"
	"net"
)

func HandleConnection(conn net.Conn) {
	message := "Welcome to Freedom Server!\n"
	defer fmt.Println("Client conn close")
	defer conn.Close()
	_, err := conn.Write([]byte(message))
	fmt.Println(conn.RemoteAddr())
	if err != nil {
		log.Printf("Client cannot connection error %v", err)
	}

}
