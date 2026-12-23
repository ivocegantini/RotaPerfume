package bootstrap

import (
	"fmt"
	"strings"

	"github.com/rotaperfumes/rotaperfumes-api/internal/httpx"
)

// Servico é uma das 4 APIs separadas (ARQ-10). ServicoTodos = monólito (dev).
type Servico string

const (
	ServicoTodos        Servico = ""
	ServicoCatalogo     Servico = "catalogo"
	ServicoComercial    Servico = "comercial"
	ServicoAutenticacao Servico = "autenticacao"
	ServicoVendas       Servico = "vendas"
)

// Servicos lista as 4 APIs na ordem do Caddyfile.qa.
func Servicos() []Servico {
	return []Servico{ServicoCatalogo, ServicoComercial, ServicoAutenticacao, ServicoVendas}
}

// BasesDoServico: caminho base de cada API (casa a base exata ou base+"/...").
// Fonte da verdade do roteamento do deploy/Caddyfile.qa (teste confere).
var BasesDoServico = map[Servico][]string{
	ServicoCatalogo: {"/api/produtos", "/api/loja/produtos", "/api/loja/filtros",
		"/api/public/produtos/imagens", "/api/estoque"},
	ServicoComercial: {"/api/vendedores", "/api/clientes", "/api/oportunidades", "/api/visitas"},
	ServicoAutenticacao: {"/api/auth", "/api/usuarios", "/api/admin", "/api/senha-historico",
		"/api/ambiente"},
	ServicoVendas: {"/api/pedidos", "/api/pagamentos", "/api/loja/minhas-compras",
		"/api/loja/checkout", "/api/loja/pagamentos", "/api/dashboard"},
}

// rotasComuns: presentes em todas as APIs (healthcheck do Caddy e do smoke).
var rotasComuns = map[string]bool{"/health": true}

// ParseServico valida o nome vindo do binário/ambiente.
func ParseServico(s string) (Servico, error) {
	sv := Servico(strings.ToLower(strings.TrimSpace(s)))
	if sv == ServicoTodos {
		return sv, nil
	}
	if _, ok := BasesDoServico[sv]; ok {
		return sv, nil
	}
	return "", fmt.Errorf("serviço desconhecido %q (catalogo, comercial, autenticacao, vendas)", s)
}

// Nome para log: "todos" no monólito.
func (s Servico) Nome() string {
	if s == ServicoTodos {
		return "todos"
	}
	return string(s)
}

// ServicoDoPadrao diz a API dona do padrão de rota ("" = comum ou sem dono).
func ServicoDoPadrao(padrao string) Servico {
	for _, sv := range Servicos() {
		for _, base := range BasesDoServico[sv] {
			if padrao == base || strings.HasPrefix(padrao, base+"/") {
				return sv
			}
		}
	}
	return ServicoTodos
}

// atende diz se a API s registra a rota (monólito registra todas).
func (s Servico) atende(padrao string) bool {
	return s == ServicoTodos || rotasComuns[padrao] || ServicoDoPadrao(padrao) == s
}

// temCatalogo/temAutenticacao/temVendas: o que cada processo liga além das rotas.
func (s Servico) temCatalogo() bool     { return s == ServicoTodos || s == ServicoCatalogo }
func (s Servico) temAutenticacao() bool { return s == ServicoTodos || s == ServicoAutenticacao }
func (s Servico) temVendas() bool       { return s == ServicoTodos || s == ServicoVendas }

// RotasDoServico filtra a tabela declarativa para a API s.
func RotasDoServico(s Servico, todas []httpx.Rota) []httpx.Rota {
	out := make([]httpx.Rota, 0, len(todas))
	for _, rt := range todas {
		if s.atende(rt.Padrao) {
			out = append(out, rt)
		}
	}
	return out
}

// TabelaDeRotas expõe a tabela completa (teste ARQ-10: toda rota tem dono).
func TabelaDeRotas(h Handlers) []httpx.Rota { return rotas(h) }
