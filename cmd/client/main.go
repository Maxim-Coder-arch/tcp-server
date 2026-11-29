package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:8000")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	
	fmt.Print("Enter message: ")

	scanner := bufio.NewScanner(os.Stdin)

	if scanner.Scan() {
		message := scanner.Text()

		_, err = fmt.Fprintln(conn, message)
		if err != nil {
			log.Fatal(err)
		}
	}

	response, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Server response:", response)
}