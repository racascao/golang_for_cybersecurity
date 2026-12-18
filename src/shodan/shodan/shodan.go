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
