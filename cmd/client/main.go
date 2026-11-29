package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:8000")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	fmt.Println("Connected to server!")
	fmt.Println("Type /help to see available commands.")

	input := bufio.NewScanner(os.Stdin)
	reader := bufio.NewReader(conn)

	for {
		fmt.Print("> ")

		if !input.Scan() {
			break
		}

		message := input.Text()

		_, err = fmt.Fprintln(conn, message)
		if err != nil {
			log.Fatal(err)
		}

		response, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal(err)
		}

		fmt.Print(response)

		if strings.TrimSpace(message) == "/quit" {
			break
		}
	}
}