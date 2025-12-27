package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
)

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}

	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Error accepting connection: %v", err)
			continue
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	clientAddr := conn.RemoteAddr().String()
	log.Printf("New client connection from: %v", clientAddr)

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			log.Printf("Error reading from client %s: %v", clientAddr, err)
			return
		}

		message := strings.TrimSpace(msg)
		log.Printf("Received message: %v", message)

		response := fmt.Sprintf("Server recieved %s\n", message)
		_, err = writer.WriteString(response)
		if err != nil {
			log.Printf("Error writing to client %s: %v", clientAddr, err)
			return
		}

		writer.Flush()

		if strings.ToLower(message) == "exit" {
			log.Printf("Exiting client: %v", clientAddr)
			return
		}
	}
}
