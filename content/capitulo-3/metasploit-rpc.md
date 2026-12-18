+++
title = '02 · Metasploit MessagePack RPC'
description = 'Laboratório com Docker Compose, autenticação, listagem de sessões e MessagePack.'
weight = 2
+++

Este exercício conecta um programa Go à API RPC do Metasploit Framework. O cliente se autentica, consulta as sessões já existentes e solicita logout. Ele não inicia módulos, explorações ou sessões.

O cliente roda no devcontainer `workspace`. O serviço `metasploit` roda em outro container. A configuração usa uma rede interna do Docker Compose e não publica a porta RPC no host.

## Visualizar a comunicação

```text
devcontainer workspace                        container metasploit
Go: MSFHOST=metasploit:55553 ── HTTP ──────> msfrpcd em 0.0.0.0:55553
                      <──── MessagePack ────
                     rede interna laboratorio

auth.login → token → session.list → auth.logout
```

`metasploit` é o nome de serviço resolvido pelo DNS da rede Compose. `localhost` dentro do workspace apontaria para o próprio workspace, não para o outro container.

A rede do workspace também tem uma rede padrão para acesso necessário ao desenvolvimento. Somente o serviço Metasploit está ligado exclusivamente à rede interna; a rede interna não equivale a uma VM nem protege contra usuários com acesso administrativo ao Docker ou ao host.

## Segurança e limites do laboratório

O RPC dá acesso poderoso ao Metasploit. Esta configuração usa HTTP sem TLS para compatibilidade com o exercício, com credenciais **apenas didáticas**. A senha padrão `somente-laboratorio` está no arquivo de configuração e não é segredo. O tráfego e o token podem ser observados por quem tiver acesso à rede ou aos containers.

Não publique a porta nem conecte containers não confiáveis à rede. A opção `internal: true` limita o acesso externo à rede Docker; não protege de administradores do host nem de outros containers que sejam conectados a ela. Para um ambiente além deste laboratório, seriam necessários TLS, gestão adequada de credenciais e controles de acesso.

O serviço não usa PostgreSQL e não persiste sessões nem dados do Metasploit. Ele escuta em `0.0.0.0` **dentro do container**, o que permite ao workspace alcançá-lo pela rede compartilhada. Nenhuma porta do host é publicada.

## 1. Docker Compose: os dois serviços

Arquivo `compose.yaml`:


````yaml
services:
  workspace:
    # Preserva a imagem Go e as ferramentas já utilizadas no devcontainer.
    build:
      context: .devcontainer
      dockerfile: Dockerfile
    volumes:
      - .:/workspaces/cybersecurity:cached
    command: sleep infinity
    environment:
      # O nome do serviço funciona como DNS dentro da rede do Compose.
      MSFHOST: metasploit:55553
      MSFUSER: msf
      # Senha exclusivamente didática; pode ser sobrescrita antes da criação.
      MSFPASS: ${MSF_LAB_PASSWORD:-somente-laboratorio}
    networks:
      - default
      - laboratorio
    depends_on:
      - metasploit

  metasploit:
    # A imagem é a usada no Compose oficial do Metasploit Framework.
    # Digest da imagem validada neste laboratório; atualizações são explícitas.
    image: metasploitframework/metasploit-framework@sha256:bd360ec67043cfaad9c76d73da3871aa3e6c0b559001ca5ef35ead92df9bc95f
    environment:
      MSF_RPC_USER: msf
      MSF_RPC_PASS: ${MSF_LAB_PASSWORD:-somente-laboratorio}
    # Executa o MessagePack RPC em primeiro plano, sem banco de dados.
    # -S desativa TLS apenas para este laboratório, pois o cliente usa HTTP.
    command: ["./msfrpcd", "-a", "0.0.0.0", "-p", "55553", "-S", "-f", "-n"]
    networks:
      - laboratorio
    # Não há ports: a API não é publicada em uma porta do host.

networks:
  # Comunicação restrita aos containers conectados a esta rede.
  laboratorio:
    internal: true
````

O serviço `workspace` usa o Dockerfile do devcontainer existente, monta o projeto em `/workspaces/cybersecurity` e permanece ativo com `sleep infinity`. A montagem permite editar os arquivos no editor e executá-los no container. A pasta montada não é uma cópia isolada: alterações aparecem no projeto.

As variáveis `MSFHOST`, `MSFUSER` e `MSFPASS` configuram o cliente. O Compose usa a mesma variável opcional `MSF_LAB_PASSWORD` para passar a senha ao serviço RPC. As variáveis de ambiente podem ser vistas por quem administra os containers; não são um cofre de segredos.

A imagem do Metasploit é fixada pelo digest mostrado no arquivo, para reproduzir a versão validada. Atualizá-la exige uma alteração explícita e nova validação.

O comando inicia `msfrpcd`: `-a 0.0.0.0` escolhe a interface de escuta no container; `-p 55553` define a porta; `-S` desativa TLS; `-f` mantém o processo em primeiro plano; `-n` desativa o banco de dados. Os argumentos são documentados pelo [código oficial do msfrpcd](https://github.com/rapid7/metasploit-framework/blob/master/msfrpcd).

`depends_on` garante a ordem de inicialização dos containers, mas **não garante que o RPC já esteja pronto**. Logo após iniciar o ambiente, uma tentativa pode falhar até o serviço terminar de carregar; tente novamente depois de verificar o status.

## 2. Configuração do devcontainer

Arquivo `.devcontainer/devcontainer.json`:


````jsonc
{
	"name": "Go e Metasploit",
	// O serviço workspace é o container que o editor abre para desenvolvimento.
	"dockerComposeFile": "../compose.yaml",
	"service": "workspace",
	"workspaceFolder": "/workspaces/cybersecurity",
	"remoteUser": "vscode",
	"postCreateCommand": "CGO_ENABLED=0 go install github.com/gohugoio/hugo@v0.169.0",
	"forwardPorts": [1313],
	"shutdownAction": "stopCompose"
}
````

`dockerComposeFile` aponta para o arquivo de serviços. `service` escolhe o container que o editor abre; `workspaceFolder` escolhe a pasta montada. `remoteUser` mantém o usuário `vscode`, `postCreateCommand` instala o Hugo no container e `forwardPorts` conserva a porta 1313 da documentação.

Ao fechar ou recriar o devcontainer, `shutdownAction: stopCompose` instrui o editor a parar os serviços do projeto Compose. O comportamento do editor e a associação ao projeto Compose precisam ser considerados caso outros fluxos usem os mesmos serviços.

## 3. Módulo Go

Arquivo `src/metasploit-minimal/go.mod`:


````go
module src/metasploit-minimal

go 1.27.4

require gopkg.in/vmihailenco/msgpack.v2 v2.9.2

require (
	github.com/golang/protobuf v1.5.2 // indirect
	google.golang.org/appengine v1.6.8 // indirect
	google.golang.org/protobuf v1.26.0 // indirect
	gopkg.in/check.v1 v1.0.0-20201130134442-10cb98267c6c // indirect
)
````

O módulo permite importar `src/metasploit-minimal/rpc`. `gopkg.in/vmihailenco/msgpack.v2` é a biblioteca de MessagePack usada pelo exercício. O MessagePack representa valores estruturados em formato binário; não é criptografia.

## 4. Programa de linha de comando

Arquivo `src/metasploit-minimal/client/main.go`:


````go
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
````

`run()` lê as variáveis de ambiente. `MSFHOST` precisa ter o formato `host:porta`, sem `http://` e sem `/api`, pois o pacote RPC constrói a URL. `MSFUSER` e `MSFPASS` precisam corresponder ao servidor.

`rpc.New` cria o cliente e já faz `auth.login`. Se a autenticação falhar, `run` retorna o erro. Após sucesso, o `defer` agenda logout para o retorno de `run`, inclusive quando a listagem falha.

`SessionList` recebe as sessões da **instância de Metasploit desse serviço**. O programa não procura instâncias em outras máquinas. Uma lista vazia é um resultado esperado para um laboratório recém-iniciado e demonstra que a chamada foi concluída.

O resultado é um map, cuja ordem de iteração não é garantida. O programa copia os IDs, usa `sort.Ints` e imprime em ordem. O `main` só chama `os.Exit(1)` depois que `run` retorna, permitindo que seus `defer` executem.

Se o logout falhar, o código registra o erro, mas o resultado da listagem já concluída continua com status de sucesso. Isso é uma escolha didática desta implementação.

## 5. Cliente RPC

Arquivo `src/metasploit-minimal/rpc/msf.go`:


````go
// Package rpc implementa uma pequena parte da API MessagePack RPC do Metasploit.
package rpc

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"gopkg.in/vmihailenco/msgpack.v2"
)

// Metasploit guarda a configuração e o token de uma sessão autenticada.
type Metasploit struct {
	endpoint string
	user     string
	pass     string
	token    string
	client   *http.Client
}

// New prepara o cliente e realiza o login antes de devolvê-lo.
func New(host, user, pass string) (*Metasploit, error) {
	// SplitHostPort exige explicitamente a porta e rejeita URLs completas.
	hostname, port, err := net.SplitHostPort(host)
	if err != nil {
		return nil, fmt.Errorf("MSFHOST deve ter o formato host:porta: %w", err)
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 || hostname == "" || strings.ContainsAny(hostname, "/?#@") {
		return nil, fmt.Errorf("MSFHOST deve conter host e porta numérica válidos")
	}
	endpoint := (&url.URL{Scheme: "http", Host: host, Path: "/api"}).String()
	msf := &Metasploit{
		endpoint: endpoint, user: user, pass: pass,
		client: &http.Client{Timeout: 10 * time.Second},
	}
	if err := msf.Login(); err != nil {
		return nil, err
	}
	return msf, nil
}

// send codifica uma chamada em MessagePack, envia HTTP e decodifica a resposta.
func (msf *Metasploit) send(req, res interface{}) error {
	var buf bytes.Buffer
	if err := msgpack.NewEncoder(&buf).Encode(req); err != nil {
		return fmt.Errorf("codificar requisição: %w", err)
	}
	response, err := msf.client.Post(msf.endpoint, "binary/message-pack", &buf)
	if err != nil {
		return fmt.Errorf("enviar requisição RPC: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("serviço RPC retornou HTTP %d", response.StatusCode)
	}
	// LimitReader impede que uma resposta excessiva seja carregada em memória.
	const maxResponse = 4 << 20
	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponse+1))
	if err != nil {
		return fmt.Errorf("ler resposta RPC: %w", err)
	}
	if len(body) > maxResponse {
		return fmt.Errorf("resposta RPC excede %d bytes", maxResponse)
	}
	// Verifica o envelope de erro antes de decodificar o resultado solicitado.
	decoder := msgpack.NewDecoder(bytes.NewReader(body))
	count, err := decoder.DecodeMapLen()
	if err != nil {
		return fmt.Errorf("decodificar resposta RPC: %w", err)
	}
	var isError bool
	var message string
	for i := 0; i < count; i++ {
		// O servidor pode enviar chaves em bytes ou inteiros, não só strings.
		key, err := decoder.DecodeInterface()
		if err != nil {
			return fmt.Errorf("decodificar chave RPC: %w", err)
		}
		var name string
		switch value := key.(type) {
		case string:
			name = value
		case []byte:
			name = string(value)
		}
		switch name {
		case "error":
			err = decoder.Decode(&isError)
		case "error_message":
			err = decoder.Decode(&message)
		default:
			err = decoder.Skip()
		}
		if err != nil {
			return fmt.Errorf("decodificar campo RPC: %w", err)
		}
	}
	if isError {
		return fmt.Errorf("erro RPC: %s", message)
	}
	if err := msgpack.NewDecoder(bytes.NewReader(body)).Decode(res); err != nil {
		return fmt.Errorf("interpretar resposta RPC: %w", err)
	}
	return nil
}

// _msgpack marca as requisições como arrays, conforme exige o protocolo RPC.
type loginReq struct {
	_msgpack struct{} `msgpack:",asArray"`
	Method   string
	Username string
	Password string
}
type loginRes struct {
	Result string `msgpack:"result"`
	Token  string `msgpack:"token"`
}
type logoutReq struct {
	_msgpack    struct{} `msgpack:",asArray"`
	Method      string
	Token       string
	LogoutToken string
}
type logoutRes struct {
	Result string `msgpack:"result"`
}
type sessionListReq struct {
	_msgpack struct{} `msgpack:",asArray"`
	Method   string
	Token    string
}

// SessionListRes contém os campos retornados para uma sessão do Metasploit.
type SessionListRes struct {
	ID          uint32 `msgpack:",omitempty"`
	Type        string `msgpack:"type"`
	TunnelLocal string `msgpack:"tunnel_local"`
	TunnelPeer  string `msgpack:"tunnel_peer"`
	ViaExploit  string `msgpack:"via_exploit"`
	ViaPayload  string `msgpack:"via_payload"`
	Description string `msgpack:"desc"`
	Info        string `msgpack:"info"`
	Workspace   string `msgpack:"workspace"`
	SessionHost string `msgpack:"session_host"`
	SessionPort int    `msgpack:"session_port"`
	Username    string `msgpack:"username"`
	UUID        string `msgpack:"uuid"`
	ExploitUUID string `msgpack:"exploit_uuid"`
}

// Login troca usuário e senha por um token. Não imprime as credenciais.
func (msf *Metasploit) Login() error {
	req := &loginReq{Method: "auth.login", Username: msf.user, Password: msf.pass}
	var res loginRes
	if err := msf.send(req, &res); err != nil {
		return err
	}
	if res.Result != "success" || res.Token == "" {
		return fmt.Errorf("autenticação recusada ou token ausente")
	}
	msf.token = res.Token
	return nil
}

// Logout solicita a invalidação do token e limpa a cópia local em caso de sucesso.
func (msf *Metasploit) Logout() error {
	req := &logoutReq{Method: "auth.logout", Token: msf.token, LogoutToken: msf.token}
	var res logoutRes
	if err := msf.send(req, &res); err != nil {
		return err
	}
	if res.Result != "success" {
		return fmt.Errorf("logout RPC não confirmado")
	}
	msf.token = ""
	return nil
}

// SessionList consulta sessões existentes; não cria sessões nem executa módulos.
func (msf *Metasploit) SessionList() (map[uint32]SessionListRes, error) {
	req := &sessionListReq{Method: "session.list", Token: msf.token}
	sessions := make(map[uint32]SessionListRes)
	if err := msf.send(req, &sessions); err != nil {
		return nil, err
	}
	for id, session := range sessions {
		session.ID = id
		sessions[id] = session // valores de map são cópias e precisam ser atribuídos.
	}
	return sessions, nil
}
````

### Criar o cliente e validar o endereço

`Metasploit` armazena o endpoint, credenciais, token e `http.Client`. `net.SplitHostPort` separa host e porta; o código também verifica que a porta seja um número entre 1 e 65535 e que o host não contenha caracteres usados em caminhos ou URLs.

`url.URL` constrói `http://metasploit:55553/api`. O cliente HTTP tem timeout de dez segundos, limitando quanto tempo uma chamada pode ocupar. `New` retorna um cliente somente após a autenticação.

### Serializar, enviar e interpretar

`send` codifica o pedido no `bytes.Buffer` usando MessagePack e envia um POST com tipo `binary/message-pack`. Uma falha de transporte é retornada separadamente de um status HTTP diferente de 200. O corpo da resposta é fechado com `defer` e limitado a 4 MiB antes de ser carregado na memória.

A resposta é um mapa MessagePack. O código faz uma primeira leitura para identificar o envelope `error` e a mensagem do RPC. Algumas chaves podem ser enviadas como bytes ou números: a leitura sequencial evita usar bytes como chaves de um map Go, o que causaria um panic. Campos não necessários nessa primeira passagem são ignorados com `Skip`.

Se não houver erro RPC, uma segunda leitura do mesmo corpo preenche o tipo de resposta esperado pelo método chamado. Essa segunda decodificação mantém o código didático, ao custo de ler os bytes já armazenados duas vezes.

### Requisições como arrays

Os tipos `loginReq`, `logoutReq` e `sessionListReq` descrevem os parâmetros. O campo especial `_msgpack` com a tag `,asArray` instrui a biblioteca a serializar a struct como uma sequência, que é o formato esperado pelo RPC.

A ordem importa. O pedido de login representa o método, usuário e senha; a listagem contém método e token. O logout usa o token tanto para autenticar a chamada quanto para identificar o token a invalidar.

### Login, token e logout

`Login` envia `auth.login` e verifica se o resultado é `success` e se o token não está vazio. Assim, uma resposta sem token não passa como autenticação bem-sucedida. A senha não é impressa pelo programa.

O token passa a acompanhar as chamadas seguintes. `Logout` chama `auth.logout`, verifica a confirmação e limpa a cópia local do token em caso de sucesso.

### Listar sessões

`SessionList` pede `session.list` e decodifica um map indexado por ID. `SessionListRes` contém os campos que o Metasploit pode retornar, como tipo, informações e endpoints da sessão.

Ao iterar um map de structs, `session` é uma cópia do valor. Por isso o código acrescenta o ID à cópia e a atribui novamente a `sessions[id]`. Essa etapa não cria nem altera uma sessão no servidor: modifica apenas a representação Go.

## 6. Testes sem o Metasploit

Arquivo `src/metasploit-minimal/rpc/msf_test.go`:


````go
package rpc

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gopkg.in/vmihailenco/msgpack.v2"
)

func TestLoginSessionListLogout(t *testing.T) {
	var calls []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api" || r.Header.Get("Content-Type") != "binary/message-pack" {
			t.Errorf("requisição inesperada: %s %s %s", r.Method, r.URL.Path, r.Header.Get("Content-Type"))
		}
		var request []interface{}
		if err := msgpack.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			return
		}
		method, _ := request[0].(string)
		calls = append(calls, method)
		var response interface{}
		switch method {
		case "auth.login":
			if len(request) != 3 || request[1] != "msf" || request[2] != "senha" {
				t.Errorf("credenciais inválidas na requisição: %v", request)
			}
			response = map[string]interface{}{"result": "success", "token": "token-teste"}
		case "session.list":
			if len(request) != 2 || request[1] != "token-teste" {
				t.Errorf("token ausente em session.list")
			}
			response = map[uint32]interface{}{7: map[string]interface{}{"info": "sessão de teste"}}
		case "auth.logout":
			if len(request) != 3 || request[1] != "token-teste" || request[2] != "token-teste" {
				t.Errorf("token ausente em auth.logout")
			}
			response = map[string]interface{}{"result": "success"}
		default:
			t.Errorf("método inesperado: %s", method)
			return
		}
		if err := msgpack.NewEncoder(w).Encode(response); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	client, err := New(strings.TrimPrefix(server.URL, "http://"), "msf", "senha")
	if err != nil {
		t.Fatal(err)
	}
	sessions, err := client.SessionList()
	if err != nil || sessions[7].ID != 7 || sessions[7].Info != "sessão de teste" {
		t.Fatalf("sessões: %+v, erro: %v", sessions, err)
	}
	if err := client.Logout(); err != nil || client.token != "" {
		t.Fatalf("logout: %v; token: %q", err, client.token)
	}
	if strings.Join(calls, ",") != "auth.login,session.list,auth.logout" {
		t.Fatalf("ordem inesperada: %v", calls)
	}
}

func TestLoginErrors(t *testing.T) {
	for _, tc := range []struct {
		name, expected string
		status         int
		body           interface{}
	}{
		{"HTTP", "HTTP 503", 503, nil},
		{"erro RPC", "credenciais inválidas", 200, map[string]interface{}{"error": true, "error_message": "credenciais inválidas"}},
		{"token ausente", "token ausente", 200, map[string]interface{}{"result": "success"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				if tc.body != nil {
					msgpack.NewEncoder(w).Encode(tc.body)
				}
			}))
			defer server.Close()
			_, err := New(strings.TrimPrefix(server.URL, "http://"), "msf", "senha")
			if err == nil || !strings.Contains(err.Error(), tc.expected) {
				t.Fatalf("erro inesperado: %v", err)
			}
		})
	}
}

func TestUnexpectedResponseAndInvalidHost(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "resposta não é MessagePack")
	}))
	defer server.Close()
	_, err := New(strings.TrimPrefix(server.URL, "http://"), "msf", "senha")
	if err == nil || !strings.Contains(err.Error(), "decodificar") {
		t.Fatalf("esperado erro de decodificação: %v", err)
	}
	_, err = New("http://localhost", "msf", "senha")
	if err == nil {
		t.Fatal("esperado erro para host inválido")
	}
}
````

`httptest.NewServer` cria um servidor local que recebe MessagePack e devolve respostas controladas. Os testes conferem a ordem de login, listagem e logout, o transporte do token, a decodificação das sessões e os tratamentos de erro HTTP e RPC.

Esses testes não dependem do serviço Metasploit, mas tampouco substituem um teste de compatibilidade com a implementação real. Foram executados ambos os tipos de teste neste laboratório.

```sh
cd /workspaces/cybersecurity/src/metasploit-minimal
go test -race ./...
go vet ./...
```

## Abrir o laboratório

1. Reabra ou reconstrua o projeto no devcontainer pelo editor, pois a configuração mudou de uma imagem isolada para serviços Compose.
2. Aguarde a criação do workspace e do serviço Metasploit. O primeiro download da imagem pode levar algum tempo.
3. No terminal do **novo** devcontainer, execute:

```sh
cd /workspaces/cybersecurity/src/metasploit-minimal
go run ./client
```

Em uma instalação recém-iniciada, a saída esperada é:

```text
Nenhuma sessão ativa. Conexão RPC realizada com sucesso.
```

Se aparecer uma falha de conexão durante a inicialização, aguarde o serviço terminar de carregar e tente novamente. Uma senha divergente gera erro HTTP 401. `MSFHOST=localhost:55553` no workspace aponta para o próprio workspace; use o nome `metasploit` fornecido pela configuração.

Se você executou o teste antes de reconstruir o devcontainer, o container antigo ainda não estará conectado automaticamente à rede nova.

## Alterar a senha didática

Para usar outro valor no laboratório, defina `MSF_LAB_PASSWORD` **para o processo que inicia o Compose/devcontainer**, antes de criar os serviços. Outra opção é um arquivo `.env` na raiz do projeto:

```dotenv
MSF_LAB_PASSWORD=uma-senha-exclusiva-do-laboratorio
```

O arquivo `.env` está no `.gitignore`; confirme que não seja versionado. Esse mecanismo configura simultaneamente `MSFPASS` e `MSF_RPC_PASS` durante a criação dos containers. Após alterar o valor, recrie ambos os serviços para evitar credenciais divergentes. Não inclua senhas reais em commits, logs ou documentação.

A senha padrão já é pública no próprio arquivo Compose. Não a reutilize em outros ambientes.

## Diagnóstico

| Sintoma | Verificação |
| --- | --- |
| Nome `metasploit` não resolve | Devcontainer reconstruído e workspace na rede do Compose |
| Conexão recusada | RPC ainda iniciando ou serviço parado |
| HTTP 401 | Usuário ou senha do cliente diferentes do serviço |
| Nenhuma sessão ativa | Comunicação funcionou; não há sessão naquela instância |
| Resposta MessagePack inválida | Confirme endpoint `/api`, modo MessagePack e compatibilidade da versão |

Para examinar o status e os logs do serviço, use a interface de containers do editor ou uma interface autorizada ao daemon Docker. O nome de projeto Compose precisa coincidir com o usado ao iniciar o devcontainer; um nome diferente cria outro conjunto de serviços.

## Referências

- [RPC MessagePack do Metasploit](https://docs.metasploit.com/docs/using-metasploit/advanced/RPC/how-to-use-metasploit-messagepack-rpc.html).
- [Redes do Docker Compose](https://docs.docker.com/compose/how-tos/networking/) e [redes internas](https://docs.docker.com/reference/compose-file/networks/#internal).
- [Configuração de devcontainers com Compose](https://containers.dev/guide/dockerfile).
