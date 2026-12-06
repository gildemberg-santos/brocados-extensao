# Makefile — contrato de entrada do projeto.

BINARY := brocados-extensao
ARM64_BINARY := dist/$(BINARY)-linux-arm64
WINDOWS_BINARY := dist/$(BINARY)-windows-x64.exe

.PHONY: help setup fmt fmt-check lint test test-docs docs-check build build-arm64 build-windows check run tidy

help:
	@printf '%s\n' \
		'Comandos disponíveis:' \
		'  make setup      Baixa dependências Go' \
		'  make fmt        Formata o código Go' \
		'  make fmt-check  Verifica formatação sem alterar arquivos' \
		'  make lint       Roda golangci-lint (ou go vet)' \
		'  make test       Roda testes Go com race detector' \
		'  make test-docs  Testa o validador de documentação' \
		'  make docs-check Valida links relativos da documentação' \
		'  make build      Compila o binário' \
		'  make build-arm64 Compila para Linux ARM64 (CGO desativado)' \
		'  make build-windows Compila para Windows x64 (CGO desativado)' \
		'  make check      Roda docs + fmt-check + lint + test' \
		'  make run        Executa localmente'

setup:
	go mod download

fmt:
	gofmt -w .

fmt-check:
	@test -z "$$(gofmt -l $$(find . -name '*.go' -not -path './vendor/*'))" || \
		(printf '%s\n' 'Go precisa de gofmt:'; gofmt -l $$(find . -name '*.go' -not -path './vendor/*'); exit 1)

lint:
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		printf '%s\n' 'golangci-lint não encontrado; usando go vet.'; \
		go vet ./...; \
	fi

test:
	go test ./... -race

test-docs:
	python3 -m unittest discover -s scripts -p 'test_check_docs.py'

docs-check:
	python3 scripts/check_docs.py

build:
	go build -o $(BINARY) .

build-arm64:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o $(ARM64_BINARY) .

# GOARCH=amd64 é o nome do Go para x86-64/x64 do Windows.
build-windows:
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o $(WINDOWS_BINARY) .

check: docs-check test-docs fmt-check lint test

run:
	go run .

tidy:
	go mod tidy
