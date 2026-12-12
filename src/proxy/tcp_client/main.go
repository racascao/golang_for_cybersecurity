package main

import (
	"io"
	"log"
	"net"
)

func handler(src net.Conn) {
	dst, err := net.Dial("tcp", "localhost:20080")
	if err != nil {
		log.Println("Unable to connect to destination:", err)
		return
	}
	defer dst.Close()
	defer src.Close()

	go func() {
		if _, err := io.Copy(dst, src); err != nil {
			log.Println("Error copying from source to destination:", err)
		}
	}()
	if _, err := io.Copy(src, dst); err != nil {
		log.Println("Error copying from destination to source:", err)
	}

}

/*
*

 1. Em um terminal, inicie o servidor de eco e aguarde a mensagem `Server started on :20080`:
    ```bash
    cd /workspaces/cybersecurity/src/proxy/echo_reply
    go run main.go
    ```

 2. Em outro terminal, inicie o proxy e aguarde `Server started on :20081`:
    ```bash
    cd /workspaces/cybersecurity/src/proxy/tcp_client
    go run main.go
    ```

 3. Em um terceiro terminal, no **mesmo devcontainer**, conecte-se ao proxy:
    ```bash
    telnet 127.0.0.1 20081
    ```

Digite uma mensagem e pressione Enter; o servidor deve devolvê-la.
*/
func main() {
	listener, err := net.Listen("tcp", ":20081")
	if err != nil {
		log.Fatal("Error starting server:", err)
	}
	log.Println("Server started on :20081")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Error accepting connection:", err)
			continue
		}
		log.Println("Accepted new connection")
		go handler(conn)
	}
}
