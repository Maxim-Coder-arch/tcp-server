package main

import (
	"log"
	"tcp-server/internal/server"
)

func main() {
	srv := server.NewServer("127.0.0.1:8000")

	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
}