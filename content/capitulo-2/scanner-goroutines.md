+++
title = '02 · Scanner com goroutines'
description = 'Uma goroutine por porta: argumentos, defer, WaitGroup e limites de concorrência.'
weight = 2
+++

Em `src/scanner_port/with_goroutines/main.go`, cada porta é testada por uma goroutine. As esperas de rede podem se sobrepor: enquanto uma tentativa espera resposta, outras continuam. O programa mantém o teste TCP do scanner básico e muda a organização do trabalho.

## Código completo

````go
package main

import (
	"fmt"
	"net"
	"sync"
)

func main() {
	target := "scanme.nmap.org"
	// Wait for all goroutines to finish
	var wg sync.WaitGroup
	for port := 1; port <= 1024; port++ {
		wg.Add(1)
		go func(port int) {
			defer wg.Done()
			address := fmt.Sprintf("%s:%d", target, port)
			conn, err := net.Dial("tcp", address)
			if err != nil {
				fmt.Printf("Port %d is closed\n", port)
				fmt.Println(err)
				return
			}
			conn.Close()
			fmt.Printf("Port %d is open\n", port)
		}(port)
	}
	wg.Wait()
}
````

## 1. Estrutura e dependências

`package main` e `func main()` definem o executável. `fmt` monta o endereço e imprime mensagens; `net` estabelece as conexões. A novidade é `sync`, usado para coordenar a espera pelas goroutines com um `WaitGroup`.

O alvo continua sendo `scanme.nmap.org` e o laço continua cobrindo as portas 1 a 1024. Assim, é possível comparar as duas estratégias para o mesmo conjunto de trabalhos.

## 2. O que uma goroutine faz aqui?

```go
go func(port int) {
    // trabalho de uma porta
}(port)
```

A expressão define uma função sem nome e a chama com o valor de `port`. O prefixo `go` permite que a chamada avance concorrentemente ao laço que cria as próximas goroutines. A goroutine principal não precisa esperar essa conexão terminar para criar a seguinte.

Goroutines são unidades de execução gerenciadas pelo runtime do Go. Elas não equivalem obrigatoriamente a uma thread exclusiva do sistema operacional. Concorrência descreve tarefas que progridem em períodos sobrepostos; paralelismo descreve execução simultânea em processadores. Este exercício já pode ganhar tempo pela sobreposição da espera de rede, mesmo sem muitas tarefas consumindo CPU ao mesmo instante.

O parâmetro `port int` recebe explicitamente o número a testar. O `(port)` final fornece esse argumento na chamada. Isso torna claro qual valor pertence à tarefa. O hostname `target` é acessado pela função por estar no escopo externo e permanece sem alterações durante o trabalho.

## 3. Registrar antes de iniciar

```go
var wg sync.WaitGroup
wg.Add(1)
```

O `WaitGroup` começa com contador zero. A cada iteração, `Add(1)` registra que mais uma tarefa precisará terminar. Ele é chamado antes do `go`, de forma que a tarefa já esteja contabilizada quando puder executar.

Mover esse `Add` para dentro da goroutine mudaria a ordem possível: o programa poderia chegar a `Wait` antes de a tarefa registrar sua existência. A sequência do exemplo evita esse problema.

Pense no contador como uma lista de tarefas pendentes. Ele não guarda resultados e não restringe o número de tarefas ativas.

## 4. Concluir em todos os caminhos com defer

```go
defer wg.Done()
```

`defer` agenda uma chamada para quando a função atual retornar. Aqui a função atual é a função anônima executada pela goroutine. Tanto o retorno antecipado por erro quanto o fim normal passam pelo `Done`.

`Done()` reduz o contador em um. Cada `Add(1)` deve ter sua conclusão correspondente. Se uma tarefa esquecesse de sinalizar, a espera poderia ficar bloqueada; sinalizações excedentes também seriam um erro de programação.

O comentário em inglês do arquivo significa “aguardar todas as goroutines terminarem”. O mecanismo concreto é o equilíbrio entre `Add`, `Done` e `Wait`.

## 5. O teste de uma porta

A goroutine usa `fmt.Sprintf("%s:%d", target, port)` para montar o destino e `net.Dial("tcp", address)` para tentar a conexão. O raciocínio de rede é o mesmo do exemplo básico: sucesso representa uma conexão TCP estabelecida, sem identificação da aplicação.

Se há erro, as mensagens são impressas e `return` termina somente aquela chamada da função anônima. As outras goroutines continuam. Aqui `return` é apropriado porque cada chamada tem apenas uma porta para testar; no scanner sequencial, `continue` avançava o laço que ainda tinha outras portas.

Quando a conexão funciona, `conn.Close()` libera o recurso antes da mensagem de sucesso e do `Done` agendado.

## 6. Esperar sem interromper os trabalhos

```go
wg.Wait()
```

O `Wait` fica depois do laço que inicia as tarefas. Ele bloqueia a goroutine principal até o contador chegar a zero. Enquanto o `main` espera, as goroutines de conexão continuam avançando.

Se estivesse dentro do laço, logo após cada criação, o programa aguardaria aquela tarefa antes de criar a próxima, perdendo a sobreposição desejada. Se fosse removido sem outro mecanismo equivalente, `main` poderia retornar antes de os testes terminarem; o programa encerra quando `main` retorna, mesmo com goroutines em andamento.

## 7. O que muda na saída?

Uma porta alta pode responder antes de uma porta baixa. A ordem passa a refletir o agendamento e os tempos de resposta, não a ordem numérica do laço.

Cada falha é registrada por duas chamadas de impressão separadas. Entre elas, outra goroutine pode imprimir sua própria mensagem. Portanto, linhas vizinhas não formam necessariamente um par confiável “porta + erro” quando há muita atividade. O exemplo com workers melhora a associação ao transportar porta e erro juntos.

A ausência de uma ordenação de saída não implica, por si só, uma corrida de dados. Neste código, o `WaitGroup` coordena a espera e os workers não alteram uma coleção compartilhada de resultados. Se no futuro várias goroutines passassem a fazer `append` no mesmo slice, seria necessário coordenar esse acesso.

## 8. Limitações importantes para um scanner

Criar uma goroutine por porta não significa que todas estarão conectando exatamente ao mesmo tempo, mas permite um volume alto de tentativas concorrentes. Descritores, sockets, DNS, limites do alvo e descarte na rede podem influenciar a medição. Mais concorrência não garante resultados melhores.

O programa não impõe um teto de tarefas ativas por meio do `WaitGroup`. Ele também não define timeout explícito em `net.Dial`, e mantém a mensagem simplificada `is closed` para qualquer erro. Assim como no exemplo básico, timeout e erro de nome não comprovam porta fechada.

## Executar e comparar

No devcontainer:

```sh
cd /workspaces/cybersecurity
go run ./src/scanner_port/with_goroutines/main.go
```

Para comparar duração, é possível prefixar o comando com `time`. Compare também a ordem da saída, não somente a velocidade. Os testes usam o alvo externo fixo e os resultados variam conforme a rede.

Para compilar sem fazer conexões:

```sh
go test ./src/scanner_port/with_goroutines/main.go
```

Esse comando não representa um teste de carga ou de precisão do scanner.

## Exercício de raciocínio

Se 1023 tarefas terminarem e uma continuar esperando a rede, o `Wait` ainda aguarda essa última tarefa. Se todas terminarem, o contador chega a zero e o `main` retorna. Agora pergunte: como manter a sobreposição das esperas limitando o número de tentativas? A próxima página responde com um grupo fixo de workers.

## Referências

A documentação de [sync.WaitGroup](https://pkg.go.dev/sync#WaitGroup) descreve a coordenação, e [net.Dial](https://pkg.go.dev/net#Dial) detalha a conexão.
