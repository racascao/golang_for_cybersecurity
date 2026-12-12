package main

import (
	"fmt"
	"net"
	"sort"
	"sync"
	"time"
)

const (
	target      = "scanme.nmap.org"
	lastPort    = 1024
	workerCount = 100
	dialTimeout = 2 * time.Second
)

// result mantém a porta associada ao erro da tentativa de conexão.
type result struct {
	port int
	err  error
}

// Cada worker recebe portas até que o canal ports seja fechado e esvaziado.
// As setas indicam que ele só recebe de ports e só envia para results.
func worker(ports <-chan int, results chan<- result, wg *sync.WaitGroup) {
	defer wg.Done() // Sinaliza que este worker terminou, inclusive se não receber trabalho.

	for port := range ports {
		address := fmt.Sprintf("%s:%d", target, port)
		conn, err := net.DialTimeout("tcp", address, dialTimeout)
		if err == nil {
			conn.Close()
		}

		// Cada porta gera exatamente um resultado, inclusive em caso de erro.
		results <- result{port: port, err: err}
	}
}

func main() {
	// O buffer guarda trabalhos pendentes; seu tamanho não define quantos workers existem.
	ports := make(chan int, workerCount)
	results := make(chan result)
	var wg sync.WaitGroup
	var openPorts []int

	// Add deve ocorrer antes de iniciar os workers e antes da chamada a Wait.
	wg.Add(workerCount)
	for i := 0; i < workerCount; i++ {
		go worker(ports, results, &wg)
	}

	go func() {
		for port := 1; port <= lastPort; port++ {
			ports <- port
		}
		close(ports) // O produtor avisa que não enviará mais portas.
	}()

	go func() {
		wg.Wait()      // Espera todos os workers terminarem seus envios.
		close(results) // Só então é seguro fechar o canal compartilhado por eles.
	}()

	// range termina quando results é fechado e todos os resultados foram recebidos.
	for result := range results {
		if result.err != nil {
			// Um erro pode indicar porta fechada, timeout ou outro problema de rede.
			fmt.Printf("Port %d: connection failed: %v\n", result.port, result.err)
			continue
		}
		openPorts = append(openPorts, result.port)
	}

	sort.Ints(openPorts)
	for _, port := range openPorts {
		fmt.Printf("%d open\n", port)
	}
}
