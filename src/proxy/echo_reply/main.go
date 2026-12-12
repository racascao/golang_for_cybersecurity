package main

import (
	"io"
	"log"
	"net"
)

func echo(conn net.Conn) {
	defer conn.Close()
	buf := make([]byte, 512)
	for {
		size, err := conn.Read(buf[0:])
		if err == io.EOF {
			log.Println("Client disconnected")
			break
		}
		if err != nil {
			log.Println("Error reading from connection:", err)
			return
		}
		log.Printf("Received %d bytes: %s", size, string(buf))

		log.Println("Writing data")
		if _, err := conn.Write(buf[0:size]); err != nil {
			log.Println("Error writing to connection:", err)
			return
		}
	}
}

/**
 * Simple TCP echo server using raw I/O.
 * Listens on port 20080 and echoes back any received data.
 * for teste, in a new shell run: telnet localhost 20080
 */
func main() {
	listener, err := net.Listen("tcp", ":20080")
	if err != nil {
		log.Fatal("Error starting server:", err)
	}
	log.Println("Server started on :20080")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Error accepting connection:", err)
			continue
		}
		log.Println("Accepted new connection")
		go echo(conn)
	}
}
