+++
title = '01 · Cliente InternetDB'
description = 'Consulte um IPv4 com HTTP, interprete JSON e teste sem acesso externo.'
weight = 1
+++

Este exercício adapta o cliente Shodan do capítulo 3 para a **InternetDB**, serviço do próprio Shodan que permite consultar informações registradas sobre um IPv4. A versão usa somente a biblioteca padrão do Go e não necessita de chave de API.

A InternetDB fornece uma consulta por endereço IP, e não a busca textual da API principal. Ela também não possui os endpoints de créditos usados pelo exemplo anterior. Os dados são coletados previamente: consultar a API **não inicia um scanner contra o endereço**. A consulta real, porém, é uma requisição externa ao serviço do Shodan.

## Antes de executar: o que o resultado significa?

O serviço informa portas observadas, nomes de host, CPEs, tags e possíveis CVEs associados ao IP. A [documentação do Shodan](https://book.shodan.io/developer-apis/internetdb/) informa que os dados são atualizados semanalmente e que a lista de vulnerabilidades pode incluir correspondências verificadas e não verificadas.

Uma porta listada não garante que ela esteja aberta agora. Um CVE listado não comprova, por si só, que o serviço é vulnerável ou explorável. Uma resposta sem dados não prova que o equipamento esteja desligado ou seguro. CPEs são identificadores de produtos ou plataformas; CVEs são identificadores de vulnerabilidades conhecidas.

O serviço é gratuito para uso não comercial segundo sua [apresentação oficial](https://blog.shodan.io/introducing-the-internetdb-api/). Consulte as condições atuais antes de outros usos.

## Organização do módulo

```text
src/shodan/
├── go.mod
├── cmd/shodan/main.go
└── shodan/
    ├── shodan.go
    ├── host.go
    └── host_test.go
```

`go.mod` define o módulo `src/shodan`. O pacote `shodan` implementa o cliente e o pacote `main` contém o programa de terminal. O import `src/shodan/shodan` é formado pelo nome do módulo e pelo caminho da pasta do pacote.

O nome da pasta preserva a organização do exercício original; o endpoint e o formato de resposta agora são da InternetDB. A API original aceitava buscas como termos de pesquisa e usava uma chave. Nesta versão, o argumento é um IPv4 e não há consulta de créditos.

## 1. go.mod


````go
module src/shodan

go 1.27.4
````

A linha `module` identifica o módulo usado nos imports locais. A diretiva `go` define a versão de Go exigida pelo módulo. Os comandos de execução e teste abaixo devem ser iniciados de `src/shodan`, onde esse arquivo está localizado.

## 2. Configuração do cliente — shodan.go


````go
// Package shodan consulta informações públicas de IPs na API InternetDB.
// Esta versão usa apenas a biblioteca padrão e não precisa de chave de API.
package shodan

import (
	"net/http"
	"time"
)

// BaseURL é o endereço da API InternetDB, distinto da API principal do Shodan.
const BaseURL = "https://internetdb.shodan.io"

// Client reúne a configuração necessária para efetuar consultas.
// O cliente HTTP é reutilizado, permitindo reaproveitar conexões.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// New cria um cliente com timeout para evitar esperas indefinidas.
func New() *Client {
	return &Client{
		baseURL: BaseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}
````

O comentário `Package shodan` documenta o pacote. `BaseURL` aponta para `https://internetdb.shodan.io`; a API principal do Shodan utiliza outro domínio.

A struct `Client` guarda a URL e um `http.Client`. Esses campos começam com letra minúscula e são privados ao pacote. `New()` cria uma instância pronta para uso; iniciar a função com maiúscula a torna acessível ao programa em outro pacote.

`Timeout: 10 * time.Second` limita a duração total da requisição, inclusive a leitura da resposta. Reutilizar o `http.Client` permite reaproveitar conexões. Isso é diferente de criar um novo cliente a cada consulta.

Nos testes, o pacote consegue substituir esses campos por um servidor local. O programa de terminal usa `New()` e o endereço público padrão.

## 3. Modelo de resposta e consulta — host.go


````go
package shodan

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
)

// Host representa os campos retornados pela InternetDB para um endereço IP.
// As tags json ligam os nomes dos campos Go às propriedades da resposta.
type Host struct {
	IP        string   `json:"ip"`
	Ports     []int    `json:"ports"`
	Hostnames []string `json:"hostnames"`
	CPEs      []string `json:"cpes"`
	Tags      []string `json:"tags"`
	Vulns     []string `json:"vulns"`
}

// ErrNotFound indica que a API não possui dados para o IP consultado.
// A ausência de dados não comprova que o IP esteja offline ou protegido.
var ErrNotFound = errors.New("nenhuma informação encontrada para o IP")

// Lookup consulta um IPv4 por vez. ctx permite cancelar a operação.
// Os dados refletem coletas anteriores do serviço, não uma varredura ao vivo.
func (c *Client) Lookup(ctx context.Context, ip string) (*Host, error) {
	// Validamos antes de construir a URL: nomes de domínio, IPv6 e entradas
	// inválidas não são aceitos nesta versão do exercício.
	addr, err := netip.ParseAddr(ip)
	if err != nil || !addr.Is4() {
		return nil, fmt.Errorf("informe um endereço IPv4 válido: %q", ip)
	}

	// O IP validado é inserido como segmento do caminho, não como query string.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/"+addr.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("criar requisição: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	// Do retorna tanto a resposta HTTP quanto possíveis falhas de transporte.
	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("consultar InternetDB: %w", err)
	}
	// Após receber uma resposta, o corpo deve ser fechado em todos os caminhos.
	defer res.Body.Close()

	// Um status HTTP de erro não é, por si só, um erro retornado por Do.
	if res.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, addr)
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("InternetDB retornou HTTP %d (%s)", res.StatusCode, http.StatusText(res.StatusCode))
	}

	// Decoder lê o corpo JSON diretamente e converte suas listas em slices.
	var host Host
	if err := json.NewDecoder(res.Body).Decode(&host); err != nil {
		return nil, fmt.Errorf("interpretar resposta JSON: %w", err)
	}
	return &host, nil
}
````

### Struct e JSON

A struct `Host` representa o JSON esperado. As tags como `json:"ports"` associam cada propriedade a um campo Go. `[]int` guarda uma lista de portas e `[]string` guarda textos como hostnames e CVEs.

Os campos são exportados porque começam com maiúscula; isso permite tanto que o decodificador JSON os preencha quanto que o programa de terminal os leia.

Exemplo de formato, com dados **fictícios** para ilustrar a estrutura:

```json
{
  "ip": "192.0.2.1",
  "ports": [80, 443],
  "hostnames": ["exemplo.test"],
  "cpes": [],
  "tags": ["lab"],
  "vulns": []
}
```

O IP `192.0.2.1` é reservado para documentação: o exemplo acima não promete que a API tenha dados para ele.

### Erro identificável

`ErrNotFound` é um erro conhecido pelo pacote. Em uma resposta HTTP 404, `fmt.Errorf` usa `%w` para acrescentar contexto preservando o erro original. Assim, outro código pode usar `errors.Is(err, shodan.ErrNotFound)` sem depender do texto da mensagem.

### Validação do IP

`netip.ParseAddr(ip)` converte a string em um endereço IP. A condição `err != nil || !addr.Is4()` rejeita texto inválido, domínios e IPv6 nesta versão didática. A validação ocorre antes de qualquer solicitação HTTP. O cliente não verifica se o endereço é público; endereços privados ou reservados podem não ter informações.

### Requisição e contexto

`http.NewRequestWithContext` cria uma requisição GET para `BaseURL + "/" + IP`. A URL usa o endereço IPv4 já validado. O cabeçalho `Accept: application/json` informa o formato esperado.

O contexto pode sinalizar cancelamento enquanto a requisição está em andamento. O timeout do `http.Client` também estabelece um limite máximo de espera. Ambos são formas distintas de encerrar uma operação pendente.

### Resposta HTTP e erro de transporte

`httpClient.Do(req)` retorna erro quando, por exemplo, a conexão falha ou o contexto é cancelado. Uma resposta HTTP 404 ou 500 pode chegar **sem erro de transporte**; por isso verificamos `res.StatusCode` separadamente.

| Situação | Comportamento |
| --- | --- |
| IP inválido | Erro antes de fazer a requisição |
| Falha de rede ou cancelamento | Erro contextualizado com `%w` |
| HTTP 404 | `ErrNotFound`, com o IP |
| Outro status diferente de 200 | Erro com o código HTTP |
| HTTP 200 com JSON inválido | Erro de interpretação |
| HTTP 200 com JSON válido | Retorna a struct `Host` |

`defer res.Body.Close()` libera o corpo da resposta mesmo quando um dos tratamentos seguintes retorna erro. `json.NewDecoder(res.Body).Decode(&host)` lê o JSON diretamente do corpo e preenche a struct. O `&` entrega o endereço da variável para que o decodificador possa alterá-la.

### Limite do exemplo

O decodificador preenche apenas os campos recebidos; ele não garante, sozinho, que todas as informações estejam presentes ou sejam verdadeiras. O programa apresenta os dados como observações da API, sem validá-los contra o alvo.

## 4. Interface de linha de comando — main.go


````go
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
````

`package main` identifica o executável. `main()` chama `run()` e entrega o inteiro retornado a `os.Exit`. Separar essas funções permite que os `defer` de `run` sejam executados antes de o processo terminar.

`os.Args[0]` corresponde ao nome do programa e `os.Args[1]` ao IPv4. Se não houver exatamente um argumento, o programa escreve a orientação em `os.Stderr` e retorna código 2. Um erro da consulta retorna 1; sucesso retorna 0.

`signal.NotifyContext` cria um contexto cancelável quando o usuário pressiona Ctrl+C. `defer stop()` libera os recursos associados ao registro do sinal quando `run` termina.

`client.Lookup(ctx, os.Args[1])` faz a consulta. Se houver erro, o programa o apresenta e não tenta acessar o resultado. Em sucesso, imprime o IP, percorre as portas com `range` e usa `list` para as listas textuais. `strings.Join` junta seus elementos com vírgula. Listas vazias recebem uma mensagem explícita.

Ao pressionar Ctrl+C durante a consulta, o contexto é cancelado. `errors.Is(err, context.Canceled)` identifica esse cancelamento mesmo quando o erro está envolvido por outras mensagens criadas com `%w`. Nesse caso, o programa mostra `Consulta cancelada pelo usuário.` e retorna o código 1. Outros erros, inclusive timeout, continuam sendo apresentados como falhas de consulta.

O nome `Possíveis CVEs` reforça que o retorno não é uma confirmação de vulnerabilidade.

## 5. Testes locais — host_test.go


````go
package shodan

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// O servidor simulado permite testar o contrato HTTP sem consultar IPs reais.
func TestLookupSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/192.0.2.1" {
			t.Errorf("requisição inesperada: %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Accept") != "application/json" {
			t.Error("cabeçalho Accept ausente")
		}
		fmt.Fprint(w, `{"ip":"192.0.2.1","ports":[80,443],"hostnames":["exemplo.test"],"cpes":["cpe:/a:example:test"],"tags":["lab"],"vulns":["CVE-2020-0001"]}`)
	}))
	defer server.Close()
	client := &Client{baseURL: server.URL, httpClient: server.Client()}

	host, err := client.Lookup(context.Background(), "192.0.2.1")
	if err != nil {
		t.Fatal(err)
	}
	if host.IP != "192.0.2.1" || len(host.Ports) != 2 || host.Ports[1] != 443 ||
		len(host.Hostnames) != 1 || len(host.CPEs) != 1 || len(host.Tags) != 1 || len(host.Vulns) != 1 {
		t.Fatalf("resposta interpretada incorretamente: %+v", host)
	}
}

func TestLookupErrors(t *testing.T) {
	for _, tc := range []struct {
		name, ip, body string
		status         int
		contains       string
		notFound       bool
	}{
		{"IPv4 inválido", "exemplo.com", "", 200, "IPv4 válido", false},
		{"IPv6 não suportado", "::1", "", 200, "IPv4 válido", false},
		{"não encontrado", "192.0.2.1", "", 404, "", true},
		{"falha HTTP", "192.0.2.1", "", 429, "HTTP 429", false},
		{"JSON inválido", "192.0.2.1", "{", 200, "interpretar resposta JSON", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			client := &Client{baseURL: server.URL, httpClient: server.Client()}
			_, err := client.Lookup(context.Background(), tc.ip)
			if err == nil || (tc.contains != "" && !strings.Contains(err.Error(), tc.contains)) {
				t.Fatalf("erro inesperado: %v", err)
			}
			if tc.notFound && !errors.Is(err, ErrNotFound) {
				t.Fatalf("esperado ErrNotFound: %v", err)
			}
		})
	}
}

func TestLookupCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := New().Lookup(ctx, "192.0.2.1")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("esperado cancelamento, recebido: %v", err)
	}
}
````

`httptest.NewServer` inicia um servidor HTTP temporário no loopback. Isso permite controlar o status e o JSON sem consultar o serviço real nem outros IPs.

O teste de sucesso verifica o método GET, o caminho, o cabeçalho e a interpretação dos campos. A tabela de erros exercita IPv4 inválido, IPv6, 404, 429 e JSON malformado. O teste de cancelamento usa um contexto já cancelado e verifica `context.Canceled` com `errors.Is`.

O IP de documentação no teste é usado apenas como texto na URL do servidor simulado; o programa não se conecta àquele IP.

## Executar os testes sem internet

No devcontainer:

```sh
cd /workspaces/cybersecurity/src/shodan
go test ./...
```

Para verificar possíveis corridas de dados durante os testes e executar a análise estática:

```sh
go test -race ./...
go vet ./...
```

Esses testes usam o servidor local simulado. Não demonstram que a InternetDB esteja disponível naquele momento e não precisam de `SHODAN_API_KEY`.

## Fazer uma consulta real

No mesmo diretório do módulo, informe um IPv4 público que você esteja autorizado a consultar:

```sh
go run ./cmd/shodan <IPV4_PUBLICO>
```

Substitua `<IPV4_PUBLICO>` pelo endereço, sem os sinais `<` e `>`. O programa se conectará a `internetdb.shodan.io`, enviando o IP consultado no caminho da URL. Não há chave ou senha, mas o endereço consultado será recebido pelo serviço externo.

Portas e nomes variam conforme os dados disponíveis. Caso não existam dados, a API pode responder 404 e o programa apresentará uma mensagem de erro. Uma consulta bem-sucedida com listas vazias não deve ser confundida com essa resposta.

Para encerrar uma requisição pendente, pressione Ctrl+C. Se a API não responder, o cliente também tem um timeout de dez segundos.

## Comparação com os scanners do capítulo 2

Os scanners tentam conectar diretamente às portas do destino escolhido, observando o resultado naquele momento. Este cliente consulta um banco de dados externo a respeito de um IP. Ele não estabelece conexões TCP às portas listadas, não verifica o estado atual e não substitui uma avaliação autorizada.

## Referências

- [Documentação da InternetDB](https://book.shodan.io/developer-apis/internetdb/) e [esquema OpenAPI](https://internetdb.shodan.io/docs).
- [net/http](https://pkg.go.dev/net/http), [encoding/json](https://pkg.go.dev/encoding/json), [net/netip](https://pkg.go.dev/net/netip) e [context](https://pkg.go.dev/context).
- [net/http/httptest](https://pkg.go.dev/net/http/httptest) para testes HTTP locais.
