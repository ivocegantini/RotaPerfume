// Command autenticacao sobe só a API autenticacao (ARQ-10) na porta 8080; rotas em
// bootstrap.BasesDoServico, roteadas pelo deploy/Caddyfile.qa.
package main

import "github.com/rotaperfumes/rotaperfumes-api/internal/bootstrap"

func main() { bootstrap.Iniciar(bootstrap.ServicoAutenticacao) }
