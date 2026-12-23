# syntax=docker/dockerfile:1
# API rotaperfumes-api - build multi-stage.
#
# Contexto de build = backend/ (NAO backend/rotaperfumes-api): o go.mod da API usa
#   replace github.com/rotaperfumes/shared => ../shared
# entao o modulo shared precisa estar dentro do contexto.
#
#   docker build -t rotaperfumes-api backend/
#
# Runtime: distroless static (sem shell, sem package manager), usuario nonroot
# (uid 65532). Ja traz ca-certificates (SMTP/TLS e Turnstile via HTTPS) e
# /usr/share/zoneinfo. O fuso do processo e fixado em -03:00 pelo pacote
# shared/tz (time.FixedZone), que nao depende de base tz.

# SEC-47: bases fixadas por digest (indice multi-arch). Com tag@digest o Docker
# usa so o digest: GO_VERSION e GO_DIGEST mudam JUNTOS, iguais ao GO_IMAGE do
# Jenkinsfile (teste confere). "make deps-audit-imagens" avisa digest novo.
ARG GO_VERSION=1.27.4
ARG GO_DIGEST=sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280

# ---------- build ----------
FROM golang:${GO_VERSION}-alpine@${GO_DIGEST} AS build
WORKDIR /src

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOFLAGS=-mod=readonly

# Cache das dependencias: so os go.mod/go.sum primeiro.
COPY shared/go.mod shared/go.sum ./shared/
COPY rotaperfumes-api/go.mod rotaperfumes-api/go.sum ./rotaperfumes-api/
RUN cd rotaperfumes-api && go mod download

COPY shared/ ./shared/
COPY rotaperfumes-api/ ./rotaperfumes-api/

# ARQ-10: API=server (monolito, padrao) ou catalogo|comercial|autenticacao|vendas
# (deploy/docker-compose.qa.yml). O binario sempre sai como /app/server.
ARG API=server
RUN cd rotaperfumes-api && \
    go build -trimpath -ldflags "-s -w" -o /out/server ./cmd/${API}

# IMG-01: diretorio das imagens de produto (PRODUTO_IMAGENS_DIR). O volume
# nomeado do compose herda dono e modo deste diretorio na primeira montagem.
RUN mkdir -p /out/data/produtos-imagens && chmod 0750 /out/data/produtos-imagens

# ---------- runtime ----------
FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
WORKDIR /app
COPY --from=build /out/server /app/server
COPY --from=build --chown=65532:65532 /out/data /data
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/app/server"]
