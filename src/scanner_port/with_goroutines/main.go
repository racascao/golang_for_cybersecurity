package main

import (
	"fmt"
	"net"
	"sync"
)

func main() {
	target := "scanme.nmap.org"
	// Wait for all goroutines to finish
	var wg sync.WaitGroup
	for port := 1; port <= 1024; port++ {
		wg.Add(1)
		go func(port int) {
			defer wg.Done()
			address := fmt.Sprintf("%s:%d", target, port)
			conn, err := net.Dial("tcp", address)
			if err != nil {
				fmt.Printf("Port %d is closed\n", port)
				fmt.Println(err)
				return
			}
			conn.Close()
			fmt.Printf("Port %d is open\n", port)
		}(port)
	}
	wg.Wait()
}
