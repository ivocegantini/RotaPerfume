package routes_test

// ARQ-10: backend em 4 APIs (catalogo, comercial, autenticacao, vendas).
// Toda rota tem exatamente uma API dona (fora /health, comum); cada API só
// registra as suas; o deploy/Caddyfile.qa, o docker-compose.qa.yml e as
// contas do mariadb-docker.sh batem com bootstrap.BasesDoServico.

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rotaperfumes/rotaperfumes-api/internal/bootstrap"
	"github.com/rotaperfumes/shared/notificacao/notificacaosmtp"
	"github.com/rotaperfumes/shared/projroot"
)

func arq10Handlers(t *testing.T) bootstrap.Handlers {
	t.Helper()
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	return bootstrap.NovosHandlers(db, testCfg(), notificacaosmtp.NovoNoop())
}

func arq10Ler(t *testing.T, partes ...string) string {
	t.Helper()
	raiz, err := projroot.Find()
	require.NoError(t, err)
	b, err := os.ReadFile(filepath.Join(append([]string{raiz}, partes...)...))
	require.NoError(t, err)
	return string(b)
}

func TestARQ10_TodaRotaTemUmaAPIDona(t *testing.T) {
	todas := bootstrap.TabelaDeRotas(arq10Handlers(t))
	vistas := map[string]int{}
	for _, sv := range bootstrap.Servicos() {
		for _, rt := range bootstrap.RotasDoServico(sv, todas) {
			vistas[rt.Metodo+" "+rt.Padrao]++
		}
	}
	for _, rt := range todas {
		k := rt.Metodo + " " + rt.Padrao
		if rt.Padrao == "/health" {
			assert.Equal(t, 4, vistas[k], "/health existe nas 4 APIs")
			continue
		}
		assert.Equal(t, 1, vistas[k], "rota %s precisa de exatamente uma API dona", k)
	}
	assert.Len(t, bootstrap.RotasDoServico(bootstrap.ServicoTodos, todas), len(todas), "monólito registra todas")
}

func TestARQ10_CadaAPISoRegistraAsSuas(t *testing.T) {
	cfg := testCfg()
	h := arq10Handlers(t)
	casos := map[bootstrap.Servico][2]string{ // [própria, de outra API]
		bootstrap.ServicoCatalogo:     {"/api/loja/produtos", "/api/loja/checkout"},
		bootstrap.ServicoComercial:    {"/api/clientes", "/api/produtos"},
		bootstrap.ServicoAutenticacao: {"/api/ambiente", "/api/pedidos"},
		bootstrap.ServicoVendas:       {"/api/dashboard/metrics", "/api/auth/me"},
	}
	for sv, c := range casos {
		mux := bootstrap.HandlerHTTPDo(cfg, fakeUserStatusChecker{}, h, sv)
		rotas := bootstrap.NovoRouterDo(cfg, fakeUserStatusChecker{}, h, sv).Rotas()
		padroes := map[string]bool{}
		for _, rt := range rotas {
			padroes[rt.Padrao] = true
		}
		assert.True(t, padroes[c[0]], "%s deve registrar %s", sv, c[0])
		assert.False(t, padroes[c[1]], "%s não deve registrar %s", sv, c[1])

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
		assert.Equal(t, http.StatusOK, rec.Code, "%s /health", sv)
		rec = httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, c[1], nil))
		assert.Equal(t, http.StatusNotFound, rec.Code, "%s %s fica com outra API", sv, c[1])
	}
}

func TestARQ10_ParseServico(t *testing.T) {
	for _, sv := range bootstrap.Servicos() {
		got, err := bootstrap.ParseServico(" " + strings.ToUpper(string(sv)) + " ")
		require.NoError(t, err)
		assert.Equal(t, sv, got)
	}
	_, err := bootstrap.ParseServico("estoque")
	assert.Error(t, err)
}

// O matcher "@<api> path ..." do Caddyfile.qa = base e base/* de cada base.
func TestARQ10_CaddyfileQA_BateComBasesDoServico(t *testing.T) {
	caddy := arq10Ler(t, "deploy", "Caddyfile.qa")
	for _, sv := range bootstrap.Servicos() {
		m := regexp.MustCompile(`(?m)^\t@` + string(sv) + ` path (.+)$`).FindStringSubmatch(caddy)
		require.NotNil(t, m, "matcher @%s ausente", sv)
		got := strings.Fields(m[1])
		var want []string
		for _, b := range bootstrap.BasesDoServico[sv] {
			want = append(want, b, b+"/*")
		}
		sort.Strings(got)
		sort.Strings(want)
		assert.Equal(t, want, got, "@%s", sv)
		assert.Contains(t, caddy, "reverse_proxy api-"+string(sv)+":8080")
		assert.Contains(t, caddy, "handle /api/health/"+string(sv)+" {")
	}
	assert.NotContains(t, caddy, "api:8080", "o QA não fala com o monólito")
}

func TestARQ10_ComposeQA_E_ContasDoBanco(t *testing.T) {
	compose := arq10Ler(t, "deploy", "docker-compose.qa.yml")
	ips := map[bootstrap.Servico]string{
		bootstrap.ServicoAutenticacao: "172.30.42.10", bootstrap.ServicoCatalogo: "172.30.42.11",
		bootstrap.ServicoComercial: "172.30.42.12", bootstrap.ServicoVendas: "172.30.42.13",
	}
	for sv, ip := range ips {
		bloco := regexp.MustCompile(`(?s)\n  api-` + string(sv) + `:\n(.*?)\n\n`).FindStringSubmatch(compose)
		require.NotNil(t, bloco, "serviço api-%s ausente", sv)
		assert.Contains(t, bloco[1], "API: "+string(sv))
		assert.Contains(t, bloco[1], "ipv4_address: "+ip)
		assert.Equal(t, sv == bootstrap.ServicoCatalogo, strings.Contains(bloco[1], "produto_imagens:"), "só o catálogo monta as imagens")
	}
	assert.Contains(t, compose, "CADDYFILE: Caddyfile.qa")
	assert.Regexp(t, `(?m)^  produto_imagens:$`, compose, "mesmo volume do backup (rotaperfumes_produto_imagens)")

	sc := arq10Ler(t, "deploy", "mariadb-docker.sh")
	assert.Contains(t, sc, `readonly IP_APIS=("$IP_API" "$REDE_PREFIXO.11" "$REDE_PREFIXO.12" "$REDE_PREFIXO.13")`)
	assert.Contains(t, arq10Ler(t, "backend", "Dockerfile"), "./cmd/${API}")
	for _, sv := range bootstrap.Servicos() {
		_, err := os.Stat(filepath.Join("..", "..", "cmd", string(sv), "main.go"))
		assert.NoError(t, err, "cmd/%s", sv)
	}
}
