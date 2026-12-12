+++
title = '01 · Scanner básico'
description = 'Conexão TCP, retorno de erros e execução sequencial, passo a passo.'
weight = 1
+++

O arquivo `src/scanner_port/basic/main.go` tenta estabelecer uma conexão TCP com cada porta de 1 a 1024 de um host. Ele serve para entender o que uma ferramenta de reconhecimento realmente mede: a possibilidade de completar uma conexão a partir da máquina que está executando o programa.

## Código completo

````go
package main

import (
	"fmt"
	"net"
)

func main() {
	target := "scanme.nmap.org"
	for port := 1; port <= 1024; port++ {
		address := fmt.Sprintf("%s:%d", target, port)
		conn, err := net.Dial("tcp", address)
		if err != nil {
			fmt.Printf("Port %d is closed\n", port)
			fmt.Println(err)
			continue
		}
		conn.Close()
		fmt.Printf("Port %d is open\n", port)
	}
}
````

## 1. O que é uma porta e o que significa estar aberta?

Um endereço IP identifica uma interface de rede. Uma porta TCP ajuda o sistema operacional a encaminhar conexões para o serviço correspondente. Um servidor web pode escutar em 80 ou 443, mas o número da porta é uma convenção: encontrar 80 aberta não prova que exista HTTP ali.

Quando este scanner recebe `err == nil`, uma conexão TCP foi estabelecida. Em condições normais, isso envolve o handshake: o cliente envia SYN, o servidor responde SYN-ACK e o cliente confirma com ACK. O sistema operacional faz essa troca; o código Go solicita a conexão por meio de `net.Dial`.

Uma conexão aceita também não demonstra que há uma vulnerabilidade. O scanner não envia uma requisição de aplicação, não lê banners e não verifica versões. A observação vale para aquele destino, caminho de rede e momento.

## 2. Estrutura do programa e pacotes

`package main` identifica um programa executável e `func main()` é seu ponto de entrada. Os comandos dentro da função são executados em ordem.

`fmt` fornece formatação e impressão. `net` fornece a conexão TCP. A biblioteca padrão evita que o exercício precise construir pacotes IP ou implementar o handshake manualmente.

## 3. Definir o alvo e percorrer as portas

```go
target := "scanme.nmap.org"
for port := 1; port <= 1024; port++ {
```

`:=` declara uma variável e atribui seu primeiro valor; Go infere que `target` é uma string. O hostname pode exigir uma consulta DNS antes da conexão.

O `for` tem três partes: começa com `port = 1`, continua enquanto `port <= 1024` e incrementa `port` ao final de cada iteração. O limite é inclusivo: a porta 1024 também será testada. A porta zero fica fora do intervalo. O programa cobre somente esse subconjunto das portas TCP.

Há uma única tentativa ativa de cada vez. Enquanto uma conexão demora, nenhuma porta seguinte é testada. Esse comportamento é o ponto de comparação com as próximas versões.

## 4. Construir o endereço certo

```go
address := fmt.Sprintf("%s:%d", target, port)
```

`Sprintf` devolve uma string formatada. `%s` recebe o hostname e `%d` recebe o inteiro da porta. Na iteração 80, o resultado será `scanme.nmap.org:80`. Esse texto é usado na conexão e o mesmo número aparece na saída.

O formato é adequado ao hostname deste exercício. Em uma ferramenta que também aceita endereços IPv6 literais, `net.JoinHostPort` é uma alternativa para montar corretamente os colchetes exigidos pelo endereço. Isso seria uma evolução em outro exemplo.

## 5. Pedir uma conexão TCP

```go
conn, err := net.Dial("tcp", address)
```

Go permite retornar mais de um valor. Aqui, `conn` representa a conexão e `err` informa a falha, quando existe. A string `"tcp"` escolhe o protocolo de transporte; a função também atende outros tipos de conexão com valores diferentes.

`net.Dial` espera o resultado da tentativa antes de retornar. Esse bloqueio é normal: o programa depende de uma resposta da rede ou do término da espera determinada pelas camadas envolvidas. Não há um prazo explícito definido pelo exercício, o que pode deixá-lo lento contra destinos que descartam pacotes.

## 6. Entender o caminho de erro

```go
if err != nil {
    fmt.Printf("Port %d is closed\n", port)
    fmt.Println(err)
    continue
}
```

`nil` representa ausência de erro. Quando `err != nil`, o programa imprime uma mensagem resumida e depois o erro detalhado. `continue` pula o restante da iteração e vai à próxima porta; por isso não tenta fechar uma conexão que falhou.

A frase `is closed` é a classificação escrita pelo exercício. Ela precisa ser interpretada com cuidado:

| Observação | Uma interpretação possível | O que não concluir automaticamente |
| --- | --- | --- |
| Conexão recusada | O destino ou um intermediário rejeitou a tentativa | Que todas as máquinas do caminho foram identificadas |
| Tempo de espera esgotado | Houve perda, descarte, lentidão ou ausência de resposta | Que a porta está certamente fechada |
| Erro de DNS | O nome não foi resolvido | Que uma porta específica recusou a conexão |
| Conexão estabelecida | A tentativa TCP foi aceita | Que o serviço foi identificado ou é vulnerável |

O erro completo ajuda a separar essas situações. A mensagem resumida sozinha não fornece essa precisão.

## 7. Fechar o recurso e registrar sucesso

```go
conn.Close()
fmt.Printf("Port %d is open\n", port)
```

Depois de conectar, o scanner não precisa trocar conteúdo: ele fecha a conexão e informa o sucesso. Uma conexão usa recursos como descritores e estruturas do sistema operacional; liberá-la faz parte do ciclo de vida do programa.

O fechamento está dentro do laço. Um `defer conn.Close()` ligado à função `main` só executaria no retorno de `main`, acumulando conexões até o fim. O exemplo fecha cada uma assim que termina de usá-la. O retorno de `Close` é ignorado nesta versão.

## Executar e interpretar a saída

No terminal do devcontainer, a partir da raiz:

```sh
cd /workspaces/cybersecurity
go run ./src/scanner_port/basic/main.go
```

O destino está fixado no código. Esse comando faz tentativas externas; não é um teste exclusivamente local. Execute conforme a autorização e as condições do serviço. O resultado depende da rede e dos serviços disponíveis, portanto não existe uma lista fixa de portas que deva aparecer aberta.

Para verificar somente se o arquivo compila, sem executar o scanner:

```sh
go test ./src/scanner_port/basic/main.go
```

Sem arquivos de teste, esse comando compila o exemplo e informa `[no test files]`; ele não valida o comportamento de rede.

## O que observar ao estudar

Imagine uma porta que responde rapidamente e outra que demora dez segundos. No modelo sequencial, a demora da segunda adia todas as seguintes. O tempo total se aproxima da soma dos tempos das tentativas, além dos custos de resolução e execução. É esse tempo de espera sobreposto que as goroutines vão aproveitar.

Uma futura versão poderia distinguir os erros e configurar timeout. Como este exemplo é uma referência concluída, experimentos devem receber um novo arquivo ou diretório.

## Referências

Consulte [net.Dial](https://pkg.go.dev/net#Dial) e [net.JoinHostPort](https://pkg.go.dev/net#JoinHostPort) para aprofundar o contrato dessas funções.

