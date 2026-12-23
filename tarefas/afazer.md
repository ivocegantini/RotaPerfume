# A Fazer

> Só cards pendentes, resumidos; o histórico fica em `feito.md`. Card com `sudo` vira **execução assistida** (comando pronto; o usuário aprova e digita a senha).
> Caminhos: `SH` = `backend/shared`.

## Resumo

| Card | Prioridade | Situação | Responsável |
| --- | --- | --- | --- |
| ARQ-11 | ALTA | Jenkinsfile pronto; falta o `sudo` no servidor antes do push | 🌸 DataBrain (assistido) |
| ECOM-15 | ALTA | aguarda escolha do gateway real (fluxo pronto no ECOM-18) | 🟡 BackBrain / 🟢 FrontBrain |
| DEPLOY-14 | ALTA | antes do próximo deploy na produção | 🌸 DataBrain |

---

## ARQ-11: Jenkins do QA no `docker-compose.qa.yml` — ALTA
**Feito (local):** `Jenkinsfile` com o parâmetro `COMPOSE_ARQUIVO` (padrão `docker-compose.qa.yml`), smoke em `/api/health/<api>` e teste `jenkinsfile_compose_qa_quatro_apis_test.go`.
**Falta (assistido):** no servidor, `sudo bash deploy/mariadb-docker.sh` (contas .11-.13) **antes** do push na main; sem as contas, o smoke do QA falha.

## ECOM-15: pagamento online no checkout — ALTA
**Ação:** ligar o gateway real (Pix/cartão/boleto): o webhook chama o mesmo `ConfirmarPagamentoLoja` do ECOM-18 (pedido nasce `Aguardando pagamento`).
**Pendente:** escolha do gateway pelo usuário.

## DEPLOY-14: banco da produção na versão atual — ALTA
**Ação:** antes do deploy na produção, rodar `make db-migrar ENV_ARQUIVO=backend/.env.producao CONFIRMO_PRODUCAO=<DB_HOST>/<DB_NAME>` (idempotente; leva o banco ao `sql/schema.sql`). Sem ela, o checkout dá 500 (falta `pedidos.chave_checkout`). O QA já recebe o `sql/migracao.sql` pelo estágio `Migracoes`.
