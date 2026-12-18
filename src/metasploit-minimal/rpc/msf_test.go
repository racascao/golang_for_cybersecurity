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
