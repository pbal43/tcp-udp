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
	conn, err := net.Dial("tcp", "127.0.0.1:8080")
	if err != nil {
		panic(err)
	}

	defer conn.Close()

	fmt.Println("connect success, Write \"exit\" for close the connection")

	reader := bufio.NewReader(os.Stdin)
	connReader := bufio.NewReader(conn)
	connWriter := bufio.NewWriter(conn)

	for {
		fmt.Println("Enter the message to send: ")
		message, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal("Error reading message: ", err)
		}

		_, err = connWriter.WriteString(message)
		if err != nil {
			log.Fatal("Error writing message: ", err)
		}
		err = connWriter.Flush()
		if err != nil {
			log.Fatal("Error flushing message: ", err)
		}

		resp, err := connReader.ReadString('\n')
		if err != nil {
			log.Fatal("Error reading message: ", err)
		}

		fmt.Println("Server response: ", resp)

		if strings.ToLower(strings.TrimSpace(message)) == "exit" {
			fmt.Println("Close the connection")
			return
		}
	}
}
