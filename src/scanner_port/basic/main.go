package main

import (
	"fmt"
	"net"
)

func main() {
	target := "scanme.nmap.org"
	for port := 1; port <= 1024; port++ {
		address := fmt.Sprintf("%s:%d", target, port)
		conn, err := net.Dial("tcp", address)
		if err != nil {
			fmt.Printf("Port %d is closed\n", port)
			fmt.Println(err)
			continue
		}
		conn.Close()
		fmt.Printf("Port %d is open\n", port)
	}
}
