// Command server sobe a API completa (monólito, todas as rotas) na porta
// 8080: dev (make dev-api) e o deploy atual. As 4 APIs separadas (ARQ-10)
// ficam em cmd/{catalogo,comercial,autenticacao,vendas}.
package main

import "github.com/rotaperfumes/rotaperfumes-api/internal/bootstrap"

func main() { bootstrap.Iniciar(bootstrap.ServicoTodos) }
