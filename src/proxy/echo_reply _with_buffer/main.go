package main

import (
	"bufio"
	"io"
	"log"
	"net"
)

func echo(conn net.Conn) {
	defer conn.Close()
	buf := bufio.NewReader(conn)
	for {
		data, err := buf.ReadString('\n')
		if err == io.EOF {
			log.Println("Client disconnected")
			break
		}
		if err != nil {
			log.Println("Error reading from connection:", err)
			return
		}
		log.Printf("Received %d bytes: %s", len(data), data)

		log.Println("Writing data")
		writer := bufio.NewWriter(conn)
		if _, err := writer.WriteString(data); err != nil {
			log.Println("Error writing to connection:", err)
			return
		}
		if err := writer.Flush(); err != nil {
			log.Println("Error flushing to connection:", err)
			return
		}
	}
}

/**
 * Simple TCP echo server using buffered I/O.
 * Listens on port 20080 and echoes back any received data line by line.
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
