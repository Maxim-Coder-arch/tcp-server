package server

import (
	"bufio"
	"io"
	"log"
	"net"
	"strings"
	"time"
)

func handleClient(conn net.Conn) {
	defer conn.Close()

	addr := conn.RemoteAddr()
	log.Printf("Client connected: %s", addr)

	reader := bufio.NewReader(conn)

	for {
		err := conn.SetReadDeadline(time.Now().Add(30 * time.Second))
		if err != nil {
			log.Printf("Failed to set read deadline for %s: %v", addr, err)
			return
		}

		message, err := reader.ReadString('\n')
		
		if err != nil {
			if err == io.EOF {
				log.Printf("Client %s closed the connection", addr)
			} else {
				log.Printf("Failed to read from %s: %v", addr, err)
			}

			return
		}

		message = strings.TrimSpace(message)

		response, shouldQuit := handleCommand(message)

		_, err = conn.Write([]byte(response + "\n"))
		if err != nil {
			log.Printf("Failed to send response to %s: %v", addr, err)
			return
		}

		if shouldQuit {
			log.Printf("Client %s requested disconnect", addr)
			return
		}
	}
}