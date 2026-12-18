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
