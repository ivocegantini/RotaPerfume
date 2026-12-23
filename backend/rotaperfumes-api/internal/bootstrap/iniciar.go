package bootstrap

import (
	"log"

	"github.com/rotaperfumes/shared/cmdutil"
	"github.com/rotaperfumes/shared/config"
	"github.com/rotaperfumes/shared/vlog"
)

// Iniciar é o main comum das APIs (ARQ-10): carrega o ambiente e a config,
// valida o captcha (SEC-37) e sobe a API s (ServicoTodos = monólito de dev).
func Iniciar(s Servico) {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	log.Printf("[server] iniciando rotaperfumes-api serviço=%s", s.Nome())
	// ENV-01: backend/.env (subindo a partir do cwd); sem ele, só o ambiente.
	cmdutil.LoadEnvFromCwd()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("[server] config: %v", err)
	}
	// SEC-37: secret de teste do Turnstile não sobe em produção sem a válvula.
	if err := ValidarCaptcha(cfg); err != nil {
		log.Fatalf("[server] config: %v", err)
	}
	vlog.SetEnabled(cfg.Verbose)
	if vlog.Enabled() {
		log.Printf("[server] WARN: VERBOSE ativo — logs de rastreamento ligados; não use em produção")
	}
	log.Printf("[server] config OK: db=%s@%s jwt_issuer=%s verbose=%v",
		cfg.DBName, cfg.DBHost, cfg.JWTIssuer, cfg.Verbose)
	// SEC-29: estado do TLS com o banco (só caminho da CA e ServerName).
	log.Printf("[server] TLS do banco: %s", cfg.DBTLS.Descricao())

	RunServico(cfg, s)
}
