package server

import (
	"fmt"
	"net"
)

type Server struct {
	address string
}

func NewServer(address string) *Server {
	return &Server{
		address: address,
	}
}

func (s *Server) Start() error {
	listener, err := net.Listen("tcp", s.address)

	if err != nil {
		return fmt.Errorf("failed to start TCP server: %w", err)
	}

	defer listener.Close()

	for {
		conn, err := listener.Accept()

		if err != nil {
			return fmt.Errorf("failed to accept connection: %w", err)
		}

		go handleClient(conn)
	}
}