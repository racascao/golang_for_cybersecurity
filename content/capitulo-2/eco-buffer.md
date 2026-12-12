+++
title = '05 · Eco com buffer e linhas'
description = 'bufio.Reader, delimitador, escrita em memória e Flush no teste local.'
weight = 5
+++

O arquivo `src/proxy/echo_reply _with_buffer/main.go` cria outro servidor de eco na porta 20080. A mudança central é a leitura por linha com `bufio`: o programa procura uma quebra de linha antes de devolver o conteúdo.

O nome real do diretório contém um espaço antes de `_with_buffer`. Os comandos abaixo usam aspas para preservar esse caminho.

## Código completo

````go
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
````

## 1. O que permanece igual e o que muda?

`net.Listen("tcp", ":20080")` cria o listener. O laço de `Accept` recebe cada cliente e inicia `go echo(conn)`. Erros ao criar o listener encerram o programa; erros na aceitação são registrados e o laço continua.

Cada atendimento fecha sua própria conexão com `defer conn.Close()`. Os imports `net`, `io` e `log` mantêm as responsabilidades anteriores. `bufio` acrescenta leitura e escrita com buffers de aplicação.

A outra versão já tinha um slice de bytes como buffer. A novidade aqui não é a existência de memória intermediária, mas uma abstração que pode antecipar leituras e oferecer operações como procurar um delimitador.

## 2. Criar um leitor persistente por cliente

```go
buf := bufio.NewReader(conn)
```

O leitor envolve a mesma conexão TCP. Ele pode buscar bytes da rede e guardá-los internamente para entregar ao programa conforme as operações de leitura.

É criado antes do laço, uma vez por cliente. Isso importa porque uma leitura da rede pode trazer mais de uma linha. O leitor devolve a primeira e mantém os bytes seguintes para a próxima chamada. Recriar o leitor sem aproveitar os bytes já armazenados poderia perder dados do ponto de vista da aplicação.

## 3. Definir uma mensagem pelo delimitador

```go
data, err := buf.ReadString('\n')
```

O literal `'\n'` representa o byte de quebra de linha. `ReadString` lê até encontrar esse delimitador e o inclui na string retornada. Portanto, a resposta pode conter a quebra de linha que encerrou a mensagem.

TCP não passou a ter mensagens: o fluxo continua sendo uma sequência de bytes. A aplicação é que adotou a linha como unidade. Se uma linha chegar dividida em vários segmentos, o leitor reúne o conteúdo necessário para procurar o delimitador. Se duas linhas chegarem juntas, a chamada devolve uma e preserva o restante.

Enquanto o cliente não envia a quebra de linha e a conexão continua aberta sem erro, a operação pode continuar esperando. Esse comportamento é diferente do eco direto, que pode devolver os bytes assim que uma leitura os disponibiliza.

## 4. Ler o erro junto com os dados

O código primeiro testa `err == io.EOF` e depois outros erros. Em EOF registra a desconexão e sai; em outro erro retorna.

`ReadString` pode retornar uma string parcial junto com erro quando o fluxo termina antes de encontrar o delimitador. O exercício não ecoa essa string parcial porque verifica o erro antes de usar `data`.

Imagine um cliente que envia `ola` sem Enter e encerra o envio. O leitor pode retornar `"ola"` e EOF, mas esta versão sai antes de escrever. Isso explica por que “enviei bytes” não garante que haverá eco neste protocolo. É uma limitação documentada da versão preservada.

## 5. Registrar tamanho em bytes

```go
log.Printf("Received %d bytes: %s", len(data), data)
```

Aqui o log usa a string devolvida pela leitura, em vez de um buffer fixo inteiro. `len(data)` conta bytes, não necessariamente caracteres visíveis. Em UTF-8, letras acentuadas podem ocupar mais de um byte; o delimitador também entra na contagem.

Uma linha visível como `olá` pode ter quantidade de bytes diferente do número de letras. Esse cuidado ajuda a interpretar logs e protocolos que calculam comprimentos.

## 6. Criar o writer e escrever

```go
writer := bufio.NewWriter(conn)
if _, err := writer.WriteString(data); err != nil {
    // registra a falha
    return
}
```

O writer envolve a conexão e mantém um buffer de saída. `WriteString` pode guardar bytes nesse buffer; dependendo do tamanho e do estado do buffer, também pode escrever na conexão durante a chamada. Seu sucesso sozinho não demonstra que todos os bytes guardados já foram enviados à conexão.

O programa cria um writer em cada iteração. Isso funciona neste fluxo porque tenta esvaziá-lo antes da próxima linha. Uma versão diferente poderia reutilizar um writer por conexão para evitar recriações.

## 7. Por que Flush é necessário?

```go
if err := writer.Flush(); err != nil {
    // registra a falha
    return
}
```

`Flush` envia para o destino os bytes ainda pendentes no buffer do writer. Sem essa chamada, uma resposta pequena poderia ficar retida em memória enquanto o cliente espera o eco. Um bloqueio aparente pode, portanto, ser provocado pelo buffer da aplicação e não pelo TCP.

Sucesso em `Flush` também não é confirmação de que uma pessoa leu a resposta, ou de que uma aplicação remota a processou. O protocolo teria de definir sua própria confirmação para essa garantia.

## Teste local descrito no código

Pare qualquer outro servidor que use 20080. As duas versões de eco usam a mesma porta e devem ser testadas uma por vez.

No terminal 1 do devcontainer:

```sh
cd "/workspaces/cybersecurity/src/proxy/echo_reply _with_buffer"
go run main.go
```

Espere `Server started on :20080`. Em outro terminal no mesmo container, use o teste do comentário:

```sh
telnet localhost 20080
```

Digite uma linha e pressione Enter. A linha deve voltar e os logs devem mostrar a leitura e a escrita. Envie uma segunda linha para observar que o mesmo atendimento continua ativo.

O Telnet pode enviar por linha e fazer eco local da digitação; não é o melhor instrumento para provar o comportamento sem delimitador. Para esse experimento, use o cliente Python da [visão geral](../#testar-eco-sem-telnet) e envie explicitamente os bytes desejados.

## Conceitos complementares e limites

Um buffer interno não é, por si só, um limite de tamanho da mensagem: `ReadString` pode acumular uma linha grande até achar o delimitador. Sem limite de linha ou deadline, um cliente lento pode manter o atendimento aberto e uma linha muito longa pode consumir memória. São questões de robustez relevantes para protocolos de rede.

Em protocolos binários, uma quebra de linha pode ser apenas parte dos dados. Antes de escolher `ReadString`, defina o formato que cliente e servidor combinam. Outras alternativas incluem tamanho fixo e prefixo de comprimento. Alterações para explorar essas opções devem ficar em um novo exemplo.

## Referências

Consulte [bufio.Reader.ReadString](https://pkg.go.dev/bufio#Reader.ReadString), [bufio.Writer.WriteString](https://pkg.go.dev/bufio#Writer.WriteString) e [bufio.Writer.Flush](https://pkg.go.dev/bufio#Writer.Flush).
