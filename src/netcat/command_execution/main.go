// Exemplo do capítulo 2: conectar um cliente TCP à entrada e à saída de um shell.
// Execute e conecte o cliente em terminais do MESMO devcontainer.
// Os comandos recebidos rodam com as permissões do usuário deste processo.
package main

import (
	"errors"
	"io"
	"log"
	"net"
	"os/exec"
)

// Loopback mantém o laboratório acessível somente de dentro do container.
const listenAddress = "127.0.0.1:20082"

// handle cria um shell separado para cada conexão aceita.
func handle(conn net.Conn) {
	defer conn.Close()

	// Command prepara o processo; ainda não o inicia.
	// /bin/sh interpreta os comandos recebidos. -i pede modo interativo,
	// mas não cria um terminal (TTY): não há controle de jobs ou editor de linha.
	cmd := exec.Command("/bin/sh", "-i")

	// StdinPipe devolve a ponta em que o programa Go pode ESCREVER.
	// O shell receberá esses bytes pela sua entrada padrão (stdin).
	// Usamos uma cópia explícita para poder desbloquear a leitura da rede
	// quando o shell terminar, mesmo se o cliente não fechar a conexão.
	stdin, err := cmd.StdinPipe()
	if err != nil {
		log.Printf("Erro preparando stdin: %v", err)
		return
	}
	defer stdin.Close()

	// io.Pipe liga um writer a um reader dentro do programa Go.
	// Não é um buffer de mensagens: uma escrita espera uma leitura correspondente.
	reader, writer := io.Pipe()
	defer reader.Close()
	defer writer.Close()

	// O processo escreve sua saída no writer. Uma goroutine lerá do reader
	// para repassar esses bytes ao cliente TCP.
	// stderr também é redirecionado: erros e prompts do shell ficam visíveis.
	cmd.Stdout = writer
	cmd.Stderr = writer

	// Start inicia o shell e permite organizar as cópias concorrentemente.
	// Depois de um Start bem-sucedido, precisamos chamar Wait para liberar
	// os recursos do processo. Run seria Start seguido de Wait.
	if err := cmd.Start(); err != nil {
		log.Printf("Erro iniciando shell: %v", err)
		return
	}

	// Caminho de entrada: cliente TCP -> stdin do shell.
	// A ordem de io.Copy é sempre (destino, origem).
	inputDone := make(chan struct{})
	go func() {
		defer close(inputDone)
		if _, err := io.Copy(stdin, conn); err != nil && !errors.Is(err, net.ErrClosed) {
			log.Printf("Fim da copia de entrada: %v", err)
		}
		// EOF do cliente deve chegar ao shell como fim da entrada.
		stdin.Close()
	}()

	// Caminho de saída: stdout/stderr -> writer -> reader -> cliente TCP.
	// A goroutine é necessária porque io.Pipe é síncrono: sem consumidor,
	// a escrita de saída poderia bloquear e impedir o término do processo.
	outputDone := make(chan error, 1)
	go func() {
		_, err := io.Copy(conn, reader)
		if err != nil {
			// Se não conseguimos mais entregar a saída, liberamos a escrita
			// no pipe e interrompemos o shell desta sessão.
			reader.CloseWithError(err)
			conn.Close()
			cmd.Process.Kill()
		}
		outputDone <- err
	}()

	// Wait espera o shell e as cópias internas de stdout/stderr do os/exec.
	// A goroutine acima continua drenando o pipe durante essa espera.
	waitErr := cmd.Wait()

	// O shell acabou. Fechar o writer entrega EOF ao reader, permitindo que
	// io.Copy termine depois de encaminhar a saída pendente.
	writer.Close()
	outputErr := <-outputDone

	// Só fechamos a conexão depois de encaminhar a saída final.
	// Isso também desbloqueia a goroutine que ainda poderia estar em conn.Read.
	conn.Close()
	<-inputDone

	if waitErr != nil {
		log.Printf("Shell terminou com erro: %v", waitErr)
	}
	if outputErr != nil {
		log.Printf("Erro encaminhando saida: %v", outputErr)
	}
	log.Printf("Sessao encerrada: %s", conn.RemoteAddr())
}

// Teste local (dois terminais no mesmo devcontainer):
//
//  1. Na raiz do projeto: go run ./src/netcat/command_execution/main.go
//  2. Em outro terminal: telnet 127.0.0.1 20082
//  3. Digite: pwd
//  4. Digite: printf 'ola do shell\n'
//  5. Digite: exit
//
// exit encerra somente o shell da sessão; o servidor continua aceitando clientes.
// Ctrl+C no terminal do servidor encerra o programa. Encerre as sessões antes disso.
func main() {
	listener, err := net.Listen("tcp", listenAddress)
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()
	log.Printf("Laboratorio de execucao de comandos em %s", listenAddress)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Erro aceitando conexao: %v", err)
			continue
		}
		log.Printf("Cliente conectado: %s", conn.RemoteAddr())
		go handle(conn)
	}
}
