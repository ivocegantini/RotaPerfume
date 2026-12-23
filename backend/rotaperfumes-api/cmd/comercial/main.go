// Command comercial sobe só a API comercial (ARQ-10) na porta 8080; rotas em
// bootstrap.BasesDoServico, roteadas pelo deploy/Caddyfile.qa.
package main

import "github.com/rotaperfumes/rotaperfumes-api/internal/bootstrap"

func main() { bootstrap.Iniciar(bootstrap.ServicoComercial) }
