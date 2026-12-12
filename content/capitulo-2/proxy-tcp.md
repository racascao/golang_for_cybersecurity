+++
title = '06 · Proxy TCP bidirecional'
description = 'Duas conexões, io.Copy nos dois sentidos e um laboratório com três terminais.'
weight = 6
+++

O arquivo `src/proxy/tcp_client/main.go` implementa um proxy TCP de destino fixo. Apesar do nome da pasta, ele também é servidor: aceita clientes em 20081 e, para cada um, abre uma conexão como cliente com `localhost:20080`.

## Código completo

````go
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
````

## 1. Visualizar as duas conexões

```text
Cliente (Telnet)       Proxy Go                     Servidor de eco
porta temporária  →   20081
                      src = cliente aceito
                      dst = conexão de saída   →   20080

Bytes do cliente:  src → dst
Bytes da resposta: dst → src
```

Não existe um único socket “atravessando” o proxy. São duas conexões TCP independentes. O proxy lê bytes recebidos numa conexão e os escreve na outra. O servidor de destino observa a conexão iniciada pelo proxy, não a conexão original do cliente.

O destino é fixo. O programa não interpreta HTTP, não implementa negociação SOCKS e não escolhe o destino a partir de uma mensagem do cliente. Ele encaminha um fluxo de bytes sem compreender sua aplicação.

## 2. Receber o cliente na porta 20081

`net.Listen("tcp", ":20081")` abre o listener de entrada. Se falhar, `log.Fatal` imprime o erro e encerra o processo. A mensagem `Server started on :20081` indica que o proxy está pronto para aceitar conexões.

Dentro do laço, `listener.Accept()` recebe um cliente. A conexão é passada para `go handler(conn)`. Essa goroutine atende o cliente enquanto o `main` volta a aceitar outros. Um erro de aceitação é registrado e o laço tenta novamente.

Assim como nos ecos, não há um grupo fixo de workers nem limite explícito de clientes.

## 3. Abrir a conexão com o destino

```go
func handler(src net.Conn) {
    dst, err := net.Dial("tcp", "localhost:20080")
```

`src` é a conexão que veio do cliente. `dst` é a nova conexão criada para o servidor de eco. Esses nomes ajudam a raciocinar, mas ambas as conexões podem ler e escrever.

O `localhost` é resolvido no ambiente onde o proxy executa. Neste laboratório, o eco também precisa estar no mesmo devcontainer. Se ele estivesse em outro container, seria necessário outro endereço ou uma configuração de rede adequada; cada container tem seu próprio loopback.

A chamada de conexão não tem timeout explícito. Se falhar, o código imprime `Unable to connect to destination` e retorna do handler.

## 4. O alcance real dos defers

```go
defer dst.Close()
defer src.Close()
```

Os fechamentos são agendados depois de a conexão ao destino ter funcionado. Quando o handler retorna, os defers executam em ordem inversa: primeiro `src.Close()`, depois `dst.Close()`.

Há uma limitação concreta: se `net.Dial` falhar, a função retorna antes de agendar `src.Close()`. Portanto, este caminho não fecha explicitamente a conexão aceita do cliente. O cliente pode continuar esperando ou observar comportamentos dependentes de prazos e da liberação posterior dos recursos.

Isso não impede o teste do caminho de sucesso com o servidor de eco disponível. Uma nova versão poderia assumir a responsabilidade por fechar `src` logo na entrada da função. Esta página descreve fielmente a versão do exercício.

## 5. Ler a ordem dos argumentos de io.Copy

```go
io.Copy(dst, src)
```

A assinatura segue a ordem **destino primeiro, origem depois**. A função lê da origem e escreve no destino até o fim da leitura ou um erro. Ela faz a repetição necessária, sem exigir um laço manual com buffer no handler.

O resultado inclui quantidade de bytes copiados e erro. O exercício descarta a contagem com `_` e registra a falha. Fim normal de leitura não é registrado como erro pela cópia.

Nesse primeiro sentido, dados vindos do cliente em `src` são escritos na conexão `dst` com o eco.

## 6. Por que copiar em duas execuções concorrentes?

O código inicia `io.Copy(dst, src)` em uma goroutine e executa `io.Copy(src, dst)` na própria goroutine do handler.

Isso permite fluxo nos dois sentidos: solicitações podem sair enquanto respostas voltam. Se as cópias fossem chamadas em sequência, a primeira poderia esperar EOF do cliente antes de o programa começar a repassar qualquer resposta, deixando o cliente esperando pelo eco.

Uma única conexão TCP permite comunicação nos dois sentidos, chamada full duplex. O contrato de `net.Conn` admite chamadas de métodos por múltiplas goroutines. Ainda assim, aplicações precisam organizar quem escreve e quem lê para preservar seu próprio protocolo; aqui há uma cópia por sentido.

## 7. Encerrar os dois lados exige atenção

O handler só retorna quando a cópia `dst → src` termina. Se ela terminar, os defers fecham as conexões, o que faz operações pendentes no outro sentido também poderem terminar.

Por outro lado, o fim da cópia `src → dst` não fecha automaticamente o lado de escrita de `dst`. Uma função `io.Copy` não faz esse fechamento por conta própria.

Considere um cliente que envia bytes e depois usa um encerramento parcial do envio, continuando a esperar respostas. A primeira cópia pode terminar normalmente, mas o eco pode continuar esperando novos bytes porque o proxy não propagou o fim do envio. O handler, por sua vez, continua esperando o eco terminar. Esse é um limite da coordenação de encerramento desta versão.

Um encerramento parcial, ou half-close, termina apenas uma direção de TCP. Uma futura versão poderia estudar `CloseWrite`, espera pelas duas cópias e deadlines, considerando os tipos concretos das conexões. O exemplo atual não implementa essa coordenação completa.

## Teste local anotado no código: três terminais

Todos os terminais abaixo devem estar **no mesmo devcontainer**. Não inicie as duas versões de eco simultaneamente.

### Terminal 1: iniciar o eco

```sh
cd /workspaces/cybersecurity/src/proxy/echo_reply
go run main.go
```

Espere `Server started on :20080`.

### Terminal 2: iniciar o proxy

```sh
cd /workspaces/cybersecurity/src/proxy/tcp_client
go run main.go
```

Espere `Server started on :20081`.

### Terminal 3: entrar pelo proxy

```sh
telnet 127.0.0.1 20081
```

Digite uma mensagem e pressione Enter. Ela entra em 20081, é encaminhada para 20080 e volta pelo proxy. O eco deve registrar os bytes recebidos; o proxy deve registrar a conexão aceita.

Para comparar, conectar o cliente diretamente a 20080 contorna o proxy. Conectar a 20081 exercita os dois saltos. Você também pode usar a versão de eco com buffer como destino, parando a anterior e mantendo a porta 20080; nesse caso, Enter faz parte do protocolo por linha.

Para sair, use `Ctrl+]` e `quit` no Telnet e `Ctrl+C` nos servidores. Sem Telnet, o cliente Python da [visão geral](../#testar-eco-sem-telnet) pode usar a porta 20081.

## Interpretar falhas durante o laboratório

| Sintoma | O que verificar |
| --- | --- |
| `address already in use` | Outra instância ocupa 20080 ou 20081 |
| Cliente não conecta a 20081 | Proxy iniciado, porta correta e mesmo devcontainer |
| Proxy registra falha ao conectar ao destino | Eco iniciado em 20080 antes do cliente |
| Texto só volta depois de Enter | Leitura por linha do eco com buffer ou comportamento do cliente Telnet |
| Sessão não termina após encerrar só o envio | Limitação de propagação de half-close descrita acima |

Não confunda um proxy aceitando conexões com o destino estar saudável. O sucesso em 20081 prova somente o estabelecimento da conexão de entrada até que o encaminhamento também seja exercitado.

## Relação com segurança

Um proxy altera o caminho e o ponto de origem das conexões vistas pelo destino. Esse conceito aparece em encaminhamento de portas, segmentação e acesso a serviços internos. O programa, entretanto, não oferece autenticação, autorização, criptografia própria, limite de clientes ou política de acesso.

Se um protocolo criptografado atravessasse a cópia, seus bytes poderiam ser encaminhados sem o proxy decifrá-los; o eco do laboratório é texto simples. Um encaminhador não remove automaticamente restrições de firewall: ainda precisa alcançar o destino e ser alcançável pelo cliente conforme a rede permite.

## Referências

Veja [io.Copy](https://pkg.go.dev/io#Copy), [net.Conn](https://pkg.go.dev/net#Conn) e [net.TCPConn.CloseWrite](https://pkg.go.dev/net#TCPConn.CloseWrite) para aprofundar a cópia e o encerramento de fluxos.
