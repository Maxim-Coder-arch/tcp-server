package server

import (
	"strings"
	"time"
	"fmt"
)

func handleCommand(message string) (string, bool) {
	parts := strings.SplitN(message, " ", 2)
	command := parts[0]

	switch command {
	case "/help":
		return "Available commands: /time, /echo, /help, /quit", false

	case "/time":
		return time.Now().Format("2006-01-02 15:04:05"), false

	case "/echo":
		if len(parts) < 2 || strings.TrimSpace(parts[1]) == "" {
			return "Usage: /echo <message>", false
		}

		return fmt.Sprintf("Echo: %s", parts[1]), false

	case "/quit":
		return "Goodbye!", true

	default:
		return "Unknown command. Type /help to see available commands.", false
	}
}