+++
title = '03 · Scanner com workers'
description = 'Produtor, canais, contrapressão, resultados e encerramento coordenado.'
weight = 3
+++

O arquivo `src/scanner_port/with_workers/main.go` distribui 1024 portas entre 100 workers. Cada worker é uma goroutine que repete o mesmo ciclo: recebe uma porta, tenta conectar e envia um resultado. O limite vem da quantidade de workers e do fato de cada um realizar apenas uma tentativa por vez.

## Código completo

````go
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
````

## 1. Configuração e pacotes

`fmt` monta endereços e mensagens, `net` faz conexões, `sort` ordena as portas abertas, `sync` espera os workers e `time` representa a duração do timeout.

As constantes deixam as escolhas visíveis: `target` é o host, `lastPort` é 1024, `workerCount` é 100 e `dialTimeout` é dois segundos. Uma constante não pode receber outro valor durante a execução.

O programa tem no máximo 100 chamadas de conexão ativas. Além desses workers, existem o `main`, a goroutine produtora e a goroutine que espera os workers. Portanto, “100 workers” não significa “100 goroutines no programa inteiro”, nem impõe uma taxa exata de 100 portas por segundo.

## 2. Associar a porta ao erro

```go
type result struct {
    port int
    err  error
}
```

Uma `struct` agrupa campos relacionados. A mensagem enviada pelo worker contém o número da porta e o erro da própria tentativa. Se `err` for `nil`, a conexão foi estabelecida; caso contrário, o consumidor ainda sabe a qual porta a falha pertence.

Isso evita usar um número especial como zero para representar falha e preserva a causa do erro. A ordem de chegada deixa de importar para fazer essa associação.

## 3. Criar a fila de trabalhos e o canal de resultados

```go
ports := make(chan int, workerCount)
results := make(chan result)
```

`make` inicializa os canais. `ports` transporta inteiros e tem capacidade para 100 itens pendentes. `results` transporta valores do tipo `result` e não tem buffer.

Capacidade da fila e quantidade de workers são escolhas distintas. Alterar apenas o tamanho do buffer não cria nem elimina workers. Os dois usam a mesma constante neste exercício por conveniência.

Quando a fila está cheia e nenhum recebimento pode avançar, o envio de outra porta espera. Já um envio em `results` espera uma recepção correspondente. Essa espera cria contrapressão: se o consumidor de resultados estiver lento, os workers podem parar temporariamente de buscar trabalhos. O programa não acumula resultados indefinidamente na memória.

## 4. Definir o contrato de um worker

```go
func worker(ports <-chan int, results chan<- result, wg *sync.WaitGroup)
```

`ports <-chan int` permite somente receber trabalhos pela variável `ports`. `results chan<- result` permite somente enviar resultados. São restrições verificadas pelo compilador que ajudam a explicitar responsabilidades.

O `*` em `*sync.WaitGroup` indica um ponteiro. O `main` passa `&wg`, o endereço do coordenador, para que todos sinalizem o mesmo `WaitGroup`. Ele não deve ser copiado depois de começar a ser usado.

## 5. Processar vários trabalhos na mesma goroutine

```go
defer wg.Done()
for port := range ports {
    // uma tentativa e um resultado
}
```

O `range` recebe sucessivas portas do canal. Ele espera quando não há trabalho disponível e o canal ainda está aberto. Quando o canal é fechado, ainda consome os itens que estavam no buffer; termina quando o canal está fechado e vazio.

O `Done` é por worker, não por porta. Ele está no `defer` da função e ocorre uma vez quando o laço termina. Por isso o contador recebe `workerCount`, e não 1024.

## 6. Conectar com prazo e enviar o resultado

`fmt.Sprintf` forma `host:porta`. `net.DialTimeout` tenta estabelecer a conexão usando o prazo configurado. Esse timeout abrange a tentativa, inclusive a resolução de nome necessária; não é um prazo para qualquer leitura ou escrita futura de uma conexão já estabelecida.

Se `err == nil`, o worker fecha a conexão imediatamente. Depois envia `result{port: port, err: err}`, tanto em sucesso quanto em falha. Assim, toda porta recebida gera um resultado.

Uma porta que responde lentamente pode ultrapassar o prazo. A mensagem `connection failed` relata a falha sem afirmar uma classificação que o programa não comprovou. O scanner também não identifica aplicação, versão ou vulnerabilidade.

## 7. Iniciar os workers e o produtor

```go
wg.Add(workerCount)
for i := 0; i < workerCount; i++ {
    go worker(ports, results, &wg)
}
```

Primeiro são registradas as 100 tarefas; depois são iniciados os workers. Nenhum worker pode terminar antes de ser contabilizado. Eles compartilham a mesma fila: não existe uma distribuição fixa de dez portas por worker. Quem ficar disponível recebe o próximo trabalho.

Outra goroutine percorre de 1 até `lastPort`, envia cada inteiro com `ports <- port` e fecha `ports` ao terminar. O produtor é quem sabe que não haverá mais envios. Fechar o canal é um sinal de término da produção, não um descarte dos trabalhos pendentes.

## 8. Entender a sequência de encerramento

A sequência completa é:

1. O produtor envia todas as portas e fecha `ports`.
2. Os workers terminam os trabalhos restantes e seus laços chegam ao fim.
3. Cada worker executa `Done`; o contador chega a zero.
4. A goroutine que chamou `wg.Wait()` volta a executar e fecha `results`.
5. O `main` termina seu `range` após receber todos os resultados.

A espera ocorre numa goroutine própria. Enquanto ela espera, o `main` precisa continuar recebendo resultados. Se o `main` chamasse `Wait` antes de consumir o canal sem buffer, os workers poderiam ficar presos no envio e nunca chegar ao `Done`: seria um deadlock.

Fechar `results` antes de todos os envios terminarem também seria incorreto: enviar para canal fechado causa `panic`. Cada worker não pode fechá-lo por conta própria, porque outros workers ainda o utilizam.

## 9. Consumir e ordenar sem compartilhar o slice

```go
for result := range results {
    if result.err != nil {
        // registra a falha e continua
        continue
    }
    openPorts = append(openPorts, result.port)
}
```

Nesta região, `result` é o nome da variável recebida, não uma nova declaração de tipo. `result.port` e `result.err` acessam seus campos.

Apenas o `main` modifica `openPorts`, um slice de inteiros. Os workers enviam mensagens em vez de fazer `append` nessa coleção compartilhada. Isso simplifica a coordenação: não é necessário um mutex para esse slice neste desenho.

Depois que o canal termina, `sort.Ints(openPorts)` reorganiza os números em ordem crescente. O último laço imprime essa lista. As mensagens de falha aparecem durante o processamento, enquanto a lista ordenada de portas abertas é mostrada ao final.

## 10. Por que o exemplo original dispensava WaitGroup?

Na versão anterior, cada porta gerava um resultado e o `main` recebia exatamente 1024 deles. Essa contagem já permitia saber que as 1024 tentativas tinham produzido seus resultados. O `WaitGroup` não era obrigatório naquele fluxo.

Nesta versão, o consumidor usa `range results` e precisa que alguém feche esse canal. O `WaitGroup` coordena o término dos workers para tornar esse fechamento seguro. A escolha depende de como o programa representa o fim dos trabalhos.

## Executar e observar

No devcontainer:

```sh
cd /workspaces/cybersecurity
go run ./src/scanner_port/with_workers/main.go
```

O comando usa o alvo externo fixo. Para somente compilar:

```sh
go test ./src/scanner_port/with_workers/main.go
```

Observe a ordem crescente das portas abertas e compare os erros com os das outras versões. O timeout e o teto de tentativas também mudam as condições do experimento, então a comparação de duração não isola apenas o efeito dos workers.

## Para aprofundar em outro exemplo

Um limite de concorrência não é um limite de taxa: 100 workers podem produzir muitas tentativas por segundo se cada resposta for rápida. Uma ferramenta maior pode precisar de controle de taxa, cancelamento, classificação dos erros e configuração de alvo por argumentos. Essas seriam novas versões, preservando este exemplo e sua documentação.

## Referências

Leia [net.DialTimeout](https://pkg.go.dev/net#DialTimeout) para o alcance do timeout e [sync.WaitGroup](https://pkg.go.dev/sync#WaitGroup) para a espera pelas tarefas.
