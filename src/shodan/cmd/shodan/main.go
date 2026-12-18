// Comando didático para consultar um IP na API gratuita InternetDB.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"src/shodan/shodan"
)

// list mostra uma lista legível e distingue uma lista vazia de uma falha.
func list(label string, values []string) {
	if len(values) == 0 {
		fmt.Printf("%s: nenhum informado\n", label)
		return
	}
	fmt.Printf("%s: %s\n", label, strings.Join(values, ", "))
}

func main() {
	os.Exit(run())
}

// run retorna um código de saída; seus defers executam antes de os.Exit.
func run() int {
	// Os.Args[0] é o nome do programa; o primeiro argumento é o endereço IP.
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Uso: go run ./cmd/shodan <IPv4>")
		return 2
	}

	// Ctrl+C cancela a requisição pendente; stop libera os recursos do contexto.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	client := shodan.New()
	host, err := client.Lookup(ctx, os.Args[1])
	if err != nil {
		// Lookup acrescenta contexto ao erro com %w; errors.Is encontra
		// context.Canceled mesmo quando ele está dentro de outros erros.
		if errors.Is(err, context.Canceled) {
			fmt.Fprintln(os.Stderr, "Consulta cancelada pelo usuário.")
			return 1
		}
		fmt.Fprintln(os.Stderr, "Erro:", err)
		return 1
	}

	fmt.Printf("IP: %s\n", host.IP)
	if len(host.Ports) == 0 {
		fmt.Println("Portas: nenhuma informada")
	} else {
		fmt.Print("Portas:")
		for _, port := range host.Ports {
			fmt.Printf(" %d", port)
		}
		fmt.Println()
	}
	list("Hostnames", host.Hostnames)
	list("CPEs", host.CPEs)
	list("Tags", host.Tags)
	list("Possíveis CVEs", host.Vulns)
	return 0
}
