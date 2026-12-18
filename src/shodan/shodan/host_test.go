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
