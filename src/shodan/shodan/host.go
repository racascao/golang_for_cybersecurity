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
