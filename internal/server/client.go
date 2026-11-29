package server

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
)

func handleClient(conn net.Conn) {
	defer conn.Close()

	addr := conn.RemoteAddr()

	reader := bufio.NewReader(conn)

	message, err := reader.ReadString('\n')

	if err != nil {
		log.Printf("Failed to read from %s: %v", addr, err)

		return
	}

	message = strings.TrimSpace(message)

	log.Printf("Client %s sent: %s", addr, message)

	response := fmt.Sprintf("Message received: %s\n", message)

	_, err = conn.Write([]byte(response))

	if err != nil {
		log.Printf("Failed to send response to %s: %v", addr, err)

		return
	}
}