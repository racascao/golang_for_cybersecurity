// O programa consulta sessões já existentes no Metasploit via RPC.
package main

import (
	"fmt"
	"log"
	"os"
	"sort"

	"src/metasploit-minimal/rpc"
)

// run retorna erros para que seus defers sejam executados antes da saída.
func run() error {
	// No devcontainer configurado pelo Compose essas variáveis já são definidas.
	// MSFHOST é host:porta, sem esquema HTTP nem o caminho /api.
	host, user, pass := os.Getenv("MSFHOST"), os.Getenv("MSFUSER"), os.Getenv("MSFPASS")
	if host == "" || user == "" || pass == "" {
		return fmt.Errorf("configure MSFHOST, MSFUSER e MSFPASS")
	}

	// New autentica e guarda um token usado nas chamadas seguintes.
	msf, err := rpc.New(host, user, pass)
	if err != nil {
		return fmt.Errorf("autenticar no Metasploit: %w", err)
	}
	defer func() {
		// O logout invalida o token; uma falha é informada no stderr.
		if err := msf.Logout(); err != nil {
			log.Printf("falha ao encerrar sessão RPC: %v", err)
		}
	}()

	sessions, err := msf.SessionList()
	if err != nil {
		return fmt.Errorf("listar sessões: %w", err)
	}
	if len(sessions) == 0 {
		fmt.Println("Nenhuma sessão ativa. Conexão RPC realizada com sucesso.")
		return nil
	}

	// Maps não garantem ordem; ordenar os IDs torna a saída previsível.
	ids := make([]int, 0, len(sessions))
	for id := range sessions {
		ids = append(ids, int(id))
	}
	sort.Ints(ids)
	fmt.Println("ID    Informações")
	for _, id := range ids {
		fmt.Printf("%-5d %s\n", id, sessions[uint32(id)].Info)
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
