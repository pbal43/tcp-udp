package main

import (
	"fmt"
	"log"
	"net"
	"strings"
	"time"
)

type Client struct {
	Addr     *net.UDPAddr
	Name     string
	LastSeen time.Time
}

func main() {
	addr, err := net.ResolveUDPAddr("udp", ":8080")
	if err != nil {
		panic(err)
	}

	log.Println("Server on UDP", addr)

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		panic(err)
	}

	defer conn.Close()

	clients := make(map[string]Client)
	buffer := make([]byte, 1024)

	go func() {
		ticker := time.NewTicker(30 * time.Second)
		for range ticker.C {
			for address, client := range clients {
				now := time.Now()
				if now.Sub(client.LastSeen) > 30*time.Second {
					fmt.Printf("Client %s (%s) not active; disconnected\n", client.Name, client.Addr)
					delete(clients, address)
				}
			}
		}
	}()

	for {
		n, clientAddr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			log.Printf("Error reading from UDP: %v", err)
			continue
		}

		message := string(buffer[:n])
		clientKey := clientAddr.String()

		client, exists := clients[clientKey]
		if !exists {
			client = Client{
				Addr: clientAddr,
				Name: fmt.Sprintf("Client %s", clientKey[len(clientKey)-4:]),
			}
			clients[clientKey] = client
			fmt.Printf("New client: %s (%s) connected\n", client.Name, clientKey)
		}
		client.LastSeen = time.Now()
		clients[clientKey] = client

		// Обработка комманд
		if strings.HasPrefix(message, "/name ") {
			newName := strings.TrimSpace(strings.TrimPrefix(message, "/name "))

			if newName != "" {
				client.Name = newName
				clients[clientKey] = client
				sendToClient(conn, clientAddr, fmt.Sprintf("Your name is %s", client.Name))
				continue
			}
		}

		if strings.HasPrefix(message, "/list") {
			clientList := "Connected clients:\n"
			for _, c := range clients {
				clientList += fmt.Sprintf("- %s (%s)\n", c.Name, c.Addr.String())
			}

			sendToClient(conn, clientAddr, clientList)
			continue
		}

		if strings.HasPrefix(message, "/exit") {
			delete(clients, clientKey)
			sendToClient(conn, clientAddr, "Client disconnected\n")
			continue
		}

		chatMsg := fmt.Sprintf("[%s]: %s", client.Name, message)
		fmt.Printf("Chat message: %s\n", chatMsg)

		for _, c := range clients {
			sendToClient(conn, clientAddr, c.Name)
		}
	}
}

func sendToClient(conn *net.UDPConn, address *net.UDPAddr, message string) {
	_, err := conn.WriteToUDP([]byte(message), address)
	if err != nil {
		log.Printf("Error writing to UDP: %v", err)
	}
}
