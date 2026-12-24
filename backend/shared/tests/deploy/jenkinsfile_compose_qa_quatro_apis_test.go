package deploy_test

// ARQ-11: o Jenkins sobe o docker-compose.qa.yml (4 APIs) por padrão e o smoke
// confere o /api/health/<api> de cada uma; docker-compose.yml volta ao monólito.

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestARQ11_Jenkinsfile_ComposeQAComAsQuatroAPIs(t *testing.T) {
	jf := lerRaiz(t, "Jenkinsfile")
	// 1o build apos criar o parametro: sem o padrao no environment, "unbound variable".
	assert.Contains(t, jf, `COMPOSE_ARQUIVO      = "${params.COMPOSE_ARQUIVO ?: 'docker-compose.qa.yml'}"`)
	assert.Contains(t, jf, "choice(name: 'COMPOSE_ARQUIVO', choices: ['docker-compose.qa.yml', 'docker-compose.yml']",
		"o 1º da lista é o padrão do pollSCM")

	for _, est := range []string{"Build", "Deploy", "Smoke test"} {
		corpo := estagioJenkins(t, jf, est)
		require.Contains(t, corpo, `docker compose -f "$COMPOSE_ARQUIVO" -p "$COMPOSE_PROJECT_NAME"`, est)
		assert.Equal(t, strings.Count(corpo, "docker compose"), strings.Count(corpo, `docker compose -f "$COMPOSE_ARQUIVO"`),
			"%s: todo compose usa o arquivo escolhido", est)
	}

	smoke := estagioJenkins(t, jf, "Smoke test")
	caddy := lerRaiz(t, "deploy/Caddyfile.qa")
	compose := lerRaiz(t, "deploy/docker-compose.qa.yml")
	for _, api := range []string{"autenticacao", "catalogo", "comercial", "vendas"} {
		assert.Contains(t, smoke, "/api/health/"+api)
		assert.Contains(t, caddy, "handle /api/health/"+api+" {")
		assert.Contains(t, smoke, "api-"+api)
		assert.Contains(t, compose, "\n  api-"+api+":\n")
	}
	assert.Contains(t, smoke, `*) echo "COMPOSE_ARQUIVO invalido`)
}
