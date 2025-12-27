package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"
)

func main() {
	severAddr, err := net.ResolveUDPAddr("udp", "localhost:8080")
	if err != nil {
		log.Fatal("Error resolving address: ", err)
	}

	conn, err := net.DialUDP("udp", nil, severAddr)
	if err != nil {
		log.Fatal("Error connecting: ", err)
	}

	defer conn.Close()

	fmt.Println("Connected to UDP chat server")
	fmt.Println("Commands: ")
	fmt.Println("    /name <name> - change your name")
	fmt.Println("    /list - list of users")
	fmt.Println("    /exit - close the connection")
	fmt.Println("    <message> - send message to all users")
	fmt.Println()

	go func() {
		buffer := make([]byte, 1024)
		for {
			n, err := conn.Read(buffer)
			if err != nil {
				log.Fatal("Error reading: ", err)
			}

			message := string(buffer[:n])
			fmt.Printf("Server: %s\n", message)
		}
	}()

	reader := bufio.NewReader(os.Stdin)

	_, err = conn.Write([]byte("Hello! I'm client!\n"))
	if err != nil {
		log.Fatal("Error writing: ", err)
	}

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal("Error reading message: ", err)
		}

		message = strings.TrimSpace(message)

		_, err = conn.Write([]byte(message))

		if err != nil {
			log.Fatal("Error writing: ", err)
		}

		if strings.ToLower(message) == "/exit" {
			fmt.Println("Exiting...")
			return
		}

		time.Sleep(100 * time.Millisecond)
	}
}
