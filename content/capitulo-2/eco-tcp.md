+++
title = '04 · Servidor de eco TCP'
description = 'Listen, Accept, leitura de bytes, EOF e um teste local com Telnet.'
weight = 4
+++

O arquivo `src/proxy/echo_reply/main.go` é um servidor de eco: recebe bytes de uma conexão TCP e escreve esses bytes de volta ao cliente. Ele será o destino do proxy. Embora esteja na pasta `proxy`, sozinho não encaminha tráfego para outro servidor.

## Código completo

````go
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
````

## 1. Entender o papel do servidor

Nos scanners, `net.Dial` iniciava conexões. Aqui, `net.Listen` prepara uma porta para receber conexões e `Accept` entrega cada conexão estabelecida pelo cliente. Uma aplicação pode desempenhar os dois papéis; é o que o proxy fará depois.

`net` oferece essas operações, `io` fornece o marcador de fim de leitura `io.EOF` e `log` imprime mensagens úteis para acompanhar os eventos. `package main` e `func main()` mantêm a estrutura de executável.

## 2. Escutar na porta 20080

```go
listener, err := net.Listen("tcp", ":20080")
```

O primeiro argumento escolhe TCP. O endereço sem host explícito solicita escuta nas interfaces disponíveis, conforme a configuração da rede e do sistema. A porta usada pelo servidor é 20080.

O `listener` é o ponto de aceitação de novas conexões; não é a própria conversa com um cliente. Se a porta já estiver ocupada, a criação normalmente falha. `log.Fatal` imprime o erro e encerra o processo; nesse caminho, nenhum laço de aceitação será iniciado.

A mensagem `Server started on :20080` indica que a criação do listener funcionou. Ela é a referência para começar o teste em outro terminal.

## 3. Aceitar conexões continuamente

```go
for {
    conn, err := listener.Accept()
    // ...
    go echo(conn)
}
```

`for` sem condição repete indefinidamente. `Accept` espera uma conexão e retorna um `net.Conn` que representa aquela conversa. Quando há erro, o código registra o problema e usa `continue` para tentar aceitar novamente.

`go echo(conn)` entrega o atendimento a uma goroutine. Enquanto ela fica esperando bytes do cliente, o `main` pode voltar a `Accept` e receber outro. Se a função fosse chamada sem `go`, um cliente que mantivesse a conexão aberta poderia impedir o atendimento dos próximos.

O código não impõe um limite ao número de clientes ativos. Diferentemente dos workers do scanner, cada conexão aceita pode criar uma nova goroutine.

## 4. Assumir a responsabilidade pela conexão

```go
func echo(conn net.Conn) {
    defer conn.Close()
```

`net.Conn` é uma interface com operações como `Read`, `Write` e `Close`. A função não precisa conhecer a estrutura interna do socket para ler e escrever nele.

O `defer` garante uma tentativa de fechamento quando `echo` retorna, seja por fim de leitura ou erro. Ele pertence ao atendimento daquele cliente, por isso é um local adequado para liberar essa conexão. Não encerra o listener nem as conexões dos outros clientes.

## 5. Criar e preencher um buffer

```go
buf := make([]byte, 512)
size, err := conn.Read(buf[0:])
```

`make([]byte, 512)` cria um slice com 512 posições para bytes, inicialmente zeradas. O mesmo espaço é reutilizado em várias leituras daquele cliente. `buf[0:]` seleciona o slice do início até o fim; neste caso equivale a `buf[:]`.

`Read` preenche até o comprimento do buffer e retorna quantos bytes válidos foram lidos em `size`. Ele pode devolver apenas alguns bytes, mesmo que o cliente tenha enviado uma mensagem maior. Uma mensagem de 1000 bytes exige múltiplas leituras com esse buffer.

TCP transporta um fluxo ordenado de bytes, sem preservar fronteiras de mensagens da aplicação. Uma chamada a `Write` do cliente não corresponde obrigatoriamente a uma chamada a `Read` no servidor. O protocolo da aplicação precisa decidir como reconhecer mensagens: tamanho fixo, prefixo de comprimento ou delimitador, por exemplo.

## 6. Entender EOF e outros erros

`io.EOF` sinaliza que não há mais bytes a ler daquele fluxo de entrada. Pode aparecer após o cliente encerrar seu lado de envio; não significa necessariamente que ambos os sentidos do TCP já foram fechados.

O código verifica EOF, registra a desconexão e sai com `break`. Para outro erro, registra a falha e retorna. Nos dois casos, o `defer conn.Close()` é alcançado.

Existe uma sutileza do contrato de leitura: uma implementação de `io.Reader` pode retornar bytes válidos e um erro na mesma chamada. O código deste exercício verifica o erro antes de processar `size`, portanto não trata esse caso geral de forma completa. Uma futura versão poderia processar os bytes recebidos antes de decidir como encerrar. O teste simples com texto não exercita necessariamente essa situação.

## 7. Separar o buffer inteiro dos bytes válidos

```go
log.Printf("Received %d bytes: %s", size, string(buf))
conn.Write(buf[0:size])
```

Na escrita, `buf[0:size]` seleciona somente os bytes da leitura atual, e é isso que o cliente recebe. Já o log converte o buffer inteiro para string. Na primeira leitura, posições não preenchidas contêm zeros; em leituras posteriores, podem conter bytes remanescentes de uma mensagem anterior.

Por exemplo, após ler `abcdef`, uma leitura de `xy` pode deixar `xycdef` no início da memória reutilizada. O eco usa somente os dois bytes atuais, mas o log pode mostrar conteúdo antigo. É uma diferença importante ao interpretar evidências e ao evitar registrar dados indevidos em aplicações de rede.

A escrita registra erro, mas descarta com `_` a quantidade escrita. Uma falha após escrita parcial não provoca nova tentativa aqui; o atendimento retorna. Essa versão serve ao estudo do fluxo básico de bytes.

## Teste local descrito no código

Use dois terminais **no mesmo devcontainer**.

No terminal 1:

```sh
cd /workspaces/cybersecurity/src/proxy/echo_reply
go run main.go
```

Espere `Server started on :20080`. No terminal 2, execute o comando indicado no comentário:

```sh
telnet localhost 20080
```

Digite `ola servidor` e pressione Enter. O servidor deve registrar a leitura e devolver o conteúdo. O Telnet pode exibir localmente o que você digita; observe também os logs para distinguir digitação de resposta recebida.

Para sair do Telnet, normalmente pressione `Ctrl+]` e digite `quit`. Para parar o servidor, use `Ctrl+C` no terminal 1.

`localhost` dentro do devcontainer aponta para ele próprio. Usando todos os terminais nele, não é necessário encaminhar essas portas para o host. Se `telnet` não estiver disponível, use o cliente Python mostrado na [visão geral do capítulo](../#testar-eco-sem-telnet), também dentro do container.

## O que este exemplo permite observar em segurança?

O programa aceita conexões sem autenticação e ecoa dados sem criptografia própria. Esse comportamento é útil no laboratório para estudar conectividade; não equivale a um serviço pronto para exposição. Logs de tráfego podem conter dados sensíveis, e o tamanho do buffer limita cada leitura, não a duração total de uma conexão.

Uma conexão ociosa pode manter sua goroutine aguardando indefinidamente, pois não há deadline de leitura. Limites de clientes e prazos seriam estudos para uma nova versão.

## Referências

Os contratos estão em [net.Conn](https://pkg.go.dev/net#Conn) e [io.Reader](https://pkg.go.dev/io#Reader). Eles ajudam a distinguir quantidade lida, erro e fim do fluxo.
