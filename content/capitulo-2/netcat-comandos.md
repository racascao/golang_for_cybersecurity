+++
title = '07 · Netcat: execução de comandos'
description = 'Ligar TCP ao stdin, stdout e stderr de um processo, entendendo pipes e encerramento.'
weight = 7
+++

O exemplo `src/netcat/command_execution/main.go` completa a ideia da seção **Replicating Netcat for Command Execution**, do capítulo 2. Um cliente conecta ao programa Go; o programa inicia um shell e encaminha a entrada e a saída desse processo pela conexão.

O livro monta o handler em etapas. Para transformá-lo em uma ferramenta executável, precisamos acrescentar a estrutura de servidor com `main`, `Listen`, `Accept` e o atendimento de cada conexão. Também precisamos definir como encerrar as pontas dos pipes e da rede.

## Antes do código: onde os comandos executam?

Os comandos executam **no ambiente do servidor Go**, com as permissões do usuário que o iniciou. Neste projeto, esse ambiente é o devcontainer, que também tem acesso aos volumes montados, incluindo o projeto. O cliente envia texto; quem interpreta esse texto e executa os comandos é o shell iniciado pelo servidor.

O listener fica em `127.0.0.1:20082`, acessível pelo loopback do container. Esse exemplo fornece execução de comandos sem autenticação e sem criptografia própria; mantenha o laboratório local.

## Código completo

````go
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
````

## 1. Comparar com o proxy e com o eco

No eco, o servidor recebe bytes e devolve os mesmos bytes. No proxy, ele repassa os bytes para outro servidor TCP. Neste exemplo, o destino da entrada é um **processo local**, o shell.

```text
Terminal do cliente                Programa Go                   Processo /bin/sh
      comandos  -- TCP -->   conn -- io.Copy --> stdin   ------> interpreta comandos

      resposta  <-- TCP --  conn <-- io.Copy <-- reader
                                                  ^
                                               io.Pipe
                                                  ^
                                                writer <------ stdout e stderr
```

As duas cópias acontecem em direções diferentes e precisam avançar concorrentemente. Se o programa esperasse toda a entrada acabar para começar a entregar a saída, o cliente poderia ficar esperando a resposta de um comando enquanto o servidor ainda esperava mais entrada.

## 2. Entender stdin, stdout e stderr

Todo processo pode receber uma entrada padrão e produzir duas saídas principais:

| Fluxo | Papel | Ligação neste exemplo |
| --- | --- | --- |
| stdin | Bytes de entrada, como os comandos digitados | Recebe bytes da conexão por `StdinPipe` |
| stdout | Saída normal, como o resultado de `pwd` | Escreve no writer do `io.Pipe` |
| stderr | Erros e, frequentemente, prompts do shell | Usa o mesmo writer da saída normal |

Esses fluxos não são necessariamente um teclado e uma tela. Podem estar ligados a arquivos, pipes ou conexões por meio de cópias. O exercício explora justamente essa possibilidade de redirecionamento.

Aqui stdout e stderr se misturam na mesma saída de rede. O cliente vê ambos, mas não recebe um campo que identifique de qual fluxo cada trecho veio.

## 3. Preparar o shell não é iniciá-lo

```go
cmd := exec.Command("/bin/sh", "-i")
```

`os/exec` cria processos. `exec.Command` prepara um `Cmd`: especifica o executável e os argumentos, mas ainda não o executa. `/bin/sh` é o shell do container e `-i` solicita modo interativo.

O shell é um interpretador: entende comandos, argumentos e construções como redirecionamento e pipelines. Não é o pacote `os/exec` que interpreta uma string inteira como se ela fosse digitada em um terminal. Neste exemplo chamamos explicitamente um interpretador e entregamos o texto pela entrada dele.

Cada chamada a `handle` prepara um processo separado. Comandos que mudam o diretório do shell de uma sessão não alteram o diretório do shell de outra sessão. O diretório inicial é herdado do servidor; iniciando na raiz do projeto, `pwd` normalmente mostra `/workspaces/cybersecurity`.

## 4. O que estava implícito no trecho do livro?

O livro mostra ligações diretas como `cmd.Stdin = conn` e, em uma das versões, `cmd.Stdout = conn`. Isso é possível porque `net.Conn` pode ser lido e escrito: implementa as operações necessárias para atuar como origem e destino de bytes.

Depois o livro apresenta um writer com flush e outra solução com `io.Pipe`. São formas alternativas de ligar a saída, apresentadas progressivamente; não é preciso executar todas em sequência.

Na versão com pipe, somente criar `reader` e `writer` não entrega nada à rede. É necessário consumir o reader e escrever na conexão, por exemplo com `io.Copy(conn, reader)`. O servidor que chama o handler também precisa existir.

Nossa versão acrescenta fechamento explícito do pipe, encaminhamento de stderr, tratamento de erros e coordenação de entrada e saída. A implementação é direcionada ao Linux do devcontainer; não estamos validando as alternativas Windows discutidas pelo livro.

## 5. Por que usar StdinPipe nesta implementação?

```go
stdin, err := cmd.StdinPipe()
```

A função fornece uma ponta em que Go pode **escrever**. A ponta correspondente será a entrada padrão do processo. O nome da variável representa o destino dos comandos dentro do shell, mas, para o programa Go, ela é um writer.

Uma goroutine faz `io.Copy(stdin, conn)`: lê da conexão e escreve na entrada do shell. Quando essa leitura chega ao fim, fecha `stdin`, permitindo que o processo receba EOF na entrada.

Essa cópia explícita facilita coordenar o encerramento. Se atribuíssemos diretamente `conn` a `cmd.Stdin`, o `os/exec` poderia criar sua própria cópia de entrada e `Wait` também aguardaria essa cópia. Quando o shell termina mas o cliente mantém o socket aberto sem enviar mais bytes, a leitura da rede pode continuar esperando. Aqui controlamos essa goroutine e fechamos a conexão para desbloqueá-la depois de repassar a saída final.

`StdinPipe` e `io.Pipe` não são a mesma coisa: o primeiro prepara a ligação à entrada do processo; o segundo é a ligação síncrona dentro de Go que usamos na saída.

## 6. Como io.Pipe conecta stdout à rede?

```go
reader, writer := io.Pipe()
cmd.Stdout = writer
cmd.Stderr = writer
```

`io.Pipe` devolve duas pontas conectadas. O que é escrito em `writer` pode ser lido de `reader`. Ele não tem um buffer interno para acumular mensagens: a escrita depende de uma leitura correspondente que consuma os bytes.

O programa atribui o writer às duas saídas do comando. O `os/exec` faz a ligação entre as saídas do processo e esse writer. Outra goroutine consome o reader e repassa os bytes ao cliente.

Não há uma etapa de `Flush` do `io.Pipe`, porque não estamos usando um `bufio.Writer` nessa ligação. Isso não elimina buffers que o próprio programa executado ou as outras camadas possam ter.

## 7. Start, Wait e Run

| Método | Efeito |
| --- | --- |
| `Start` | Inicia o processo e permite que o programa Go continue |
| `Wait` | Aguarda o processo e as cópias internas necessárias, liberando recursos |
| `Run` | Executa a sequência de iniciar e esperar |

O exemplo usa `Start` e depois `Wait` para tornar visível a preparação e a coordenação das duas cópias. Depois de `Start` funcionar, é necessário chamar `Wait` para recolher o término do processo.

Quando stdout/stderr são writers que não são arquivos diretos, as cópias internas do `os/exec` também participam da espera. Por isso o reader do `io.Pipe` precisa continuar sendo consumido durante `Wait`.

## 8. A cópia de entrada e o canal inputDone

```go
inputDone := make(chan struct{})
go func() {
    defer close(inputDone)
    // copia os comandos e fecha a entrada do processo
}()
```

`chan struct{}` é usado somente como sinal: não precisamos enviar uma mensagem com conteúdo. Fechar esse canal indica que a goroutine terminou.

O handler espera com `<-inputDone` ao final, depois de fechar a conexão. Isso impede que ele considere a sessão totalmente encerrada enquanto a cópia de entrada ainda está aguardando dados da rede.

`errors.Is(err, net.ErrClosed)` permite reconhecer o erro esperado de uma leitura interrompida pelo fechamento da conexão. Essa situação faz parte do encerramento normal e não precisa aparecer como uma falha inesperada.

## 9. A cópia de saída e o canal outputDone

```go
_, err := io.Copy(conn, reader)
```

A ordem dos argumentos é destino primeiro, origem depois. A goroutine lê do pipe e escreve na conexão TCP. O cliente não recebe o objeto `Cmd`, apenas os bytes produzidos pelo processo.

`outputDone` tem capacidade para um erro: serve tanto para sinalizar conclusão quanto para transportar uma falha da cópia. Se a entrega da saída falhar, o programa fecha o reader com o erro, fecha a conexão e tenta interromper o shell daquela sessão. Fechar o reader também desbloqueia uma escrita que esteja esperando no pipe.

Isso trata a perda da saída da sessão, mas não constitui uma solução completa de supervisão de processos e descendentes.

## 10. A ordem de encerramento evita espera circular e perda da saída

No caminho normal:

1. O cliente envia `exit`, ou encerra seu lado de envio e o shell recebe EOF.
2. O shell termina e `cmd.Wait()` retorna após as cópias internas de saída.
3. O handler fecha o writer do pipe.
4. O reader recebe EOF depois dos bytes já encaminhados, e a cópia de saída termina.
5. O handler fecha a conexão TCP.
6. Uma leitura pendente na goroutine de entrada é desbloqueada.
7. O handler aguarda essa goroutine e termina a sessão.

É importante fechar o writer para produzir EOF no reader. Terminar o processo não fecha automaticamente um `io.PipeWriter` criado pelo nosso código. Também é importante deixar a saída avançar durante a espera pelo processo: esperar o processo antes de iniciar o consumidor poderia bloquear essa cadeia.

Os erros de uma sessão são registrados com `log.Printf`. Não usamos `log.Fatal` no handler, porque encerrar o processo inteiro faria cair o servidor e as outras sessões.

## 11. Completar a ferramenta com o servidor

O `main` cria um listener em `127.0.0.1:20082`, aceita uma conexão e chama `go handle(conn)`. Assim, cada cliente ganha um shell, e o listener pode aceitar o próximo.

A rede fornece a conversa; o processo fornece a interpretação dos comandos. Nenhuma das duas peças substitui a outra. Isso é o que transforma o trecho de redirecionamento em uma ferramenta executável completa.

## Teste local: dois terminais no mesmo devcontainer

No terminal 1:

```sh
cd /workspaces/cybersecurity
go run ./src/netcat/command_execution/main.go
```

Espere a mensagem de laboratório em `127.0.0.1:20082`.

No terminal 2:

```sh
telnet 127.0.0.1 20082
```

Depois de conectar, digite um comando por linha:

```sh
pwd
printf 'ola do shell\n'
printf 'mensagem de erro\n' >&2
exit
```

`pwd` mostra o diretório do shell. O primeiro `printf` escreve em stdout. O segundo redireciona a mensagem para stderr; ela também deve aparecer no cliente. `exit` encerra essa sessão e o servidor permanece disponível para outra conexão.

O shell pode avisar que não há TTY e que o controle de jobs está desativado. O modo `-i` não cria um pseudoterminal: o exemplo não oferece edição de linha completa nem os mesmos sinais e recursos de um terminal real.

O Telnet também pode exibir localmente o que você digita. Para distinguir o comando digitado da saída produzida, observe a linha com o resultado ou use o cliente Python a seguir.

## Teste sem Telnet

Com o servidor ativo, execute no mesmo devcontainer:

```sh
python3 - <<'PY'
import socket

with socket.create_connection(("127.0.0.1", 20082), timeout=3) as conn:
    conn.sendall(b"printf 'ola do processo\\n'; exit\n")
    output = bytearray()
    while True:
        chunk = conn.recv(4096)
        if not chunk:
            break
        output.extend(chunk)
    print(output.decode(errors="replace"))
PY
```

O cliente acumula a resposta até o servidor encerrar a conexão, pois o conteúdo pode chegar em várias leituras. Não é necessário chamar `shutdown` nesse teste: `exit` termina o shell e o handler fecha o socket depois de encaminhar a saída.

Ao terminar o laboratório, saia das sessões com `exit` e então pressione `Ctrl+C` no terminal do servidor.

## Limites desta versão e próximos estudos

Este programa não é um terminal remoto completo. Não há PTY, autenticação, TLS, limite de sessões ou prazos de inatividade. Um comando demorado pode manter o atendimento ativo; detectar fim da entrada não equivale a cancelar imediatamente todo processo em execução.

Os fechamentos aqui coordenam o shell principal e as cópias. Processos descendentes ou comandos em segundo plano podem herdar descritores e prolongar a espera. A interrupção do shell por `Process.Kill` não representa gerenciamento de toda uma árvore de processos. Da mesma forma, parar o servidor com `Ctrl+C` não implementa um desligamento coordenado de todas as sessões.

Esses pontos devem ser explorados em versões novas, mantendo este exemplo como referência de estudo. A ligação entre processos, interfaces de leitura/escrita e concorrência é o objetivo desta implementação.

## Referências

O exemplo acompanha a seção **Replicating Netcat for Command Execution**, de *Black Hat Go*, de Tom Steele, Chris Patten e Dan Kottmann. Os contratos de [os/exec.Cmd](https://pkg.go.dev/os/exec#Cmd), [StdinPipe](https://pkg.go.dev/os/exec#Cmd.StdinPipe) e [io.Pipe](https://pkg.go.dev/io#Pipe) ajudam a aprofundar as ligações e o ciclo de vida.
