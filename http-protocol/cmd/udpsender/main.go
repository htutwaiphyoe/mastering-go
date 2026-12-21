package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	address, addressErr := net.ResolveUDPAddr("udp", "localhost:42069")

	if addressErr != nil {
		log.Fatal(addressErr)
	}

	connection, connectionErr := net.DialUDP("udp", nil, address)

	if connectionErr != nil {
		log.Fatal(connectionErr)
	}

	defer connection.Close()

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println(">")

		str, readErr := reader.ReadString('\n')

		if readErr != nil {
			log.Fatal(readErr)
		}

		connection.Write([]byte(str))

	}

}
