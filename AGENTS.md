# AGENTS.md — Brocados Extensão

**Versão:** 1.0  
**Atualizado em:** 04/12/2026  
**Stack:** Go (CLI/serviço HTTP) · WhatsApp (whatsmeow) · SQLite (sessão local)  
**Aplica-se a:** todo o repositório

> Este arquivo é a fonte de verdade para agentes de código e para quem trabalhar no projeto. Leia inteiro antes de implementar. Em caso de conflito, prevaleça nesta ordem: **1)** este arquivo; **2)** `docs/`; **3)** o projeto principal `brocados-lanches` como referência de padrões do ecossistema.

---

## 1. Contexto e objetivo

`brocados-extensao` é a extensão local do **Brocados Lanches**. Ela recebe webhooks do projeto principal e executa integrações locais, sem concentrar regra de negócio do pedido.

- **Projeto principal:** `brocados-lanches` (fonte de verdade de pedidos, catálogo, status e regras de negócio).
- **Este projeto:** integrações locais disparadas por webhook.

**Integrações:**

| Integração | Status | Rota padrão | Objetivo |
| --- | --- | --- | --- |
| WhatsApp | ativa | `POST /send` | Enviar mensagem ao cliente/loja via WhatsApp |
| Impressão | ativa | `POST /print` | Receber conteúdo e imprimir na impressora configurada |

**Princípio central:** o `brocados-lanches` decide *o quê* e *quando* notificar; o `brocados-extensao` executa a integração local de forma segura e confiável.

---

## 2. Como um agente deve trabalhar

1. Leia este arquivo e o documento da área que vai mexer antes de editar.
2. Verifique o estado atual (`git status`, arquivos existentes). Não sobrescreva trabalho em andamento.
3. Faça a menor mudança que resolve o problema. Não misture refatoração com funcionalidade.
4. Não invente dados de negócio (telefones, mensagens padrão, fluxos do pedido). O payload do pedido vem do projeto principal.
5. **Nenhum arquivo de código nasce sem teste.** Handler, serviço, cliente de integração, utilitário ou correção de bug exige teste automatizado correspondente.
6. Rode formatação, lint e testes antes de concluir. Se algo não puder ser executado, diga explicitamente o que ficou sem verificação.
7. Atualize a documentação quando a decisão ou o contrato mudar.
8. Peça confirmação antes de adicionar dependência estrutural, trocar a stack ou mudar o contrato público.
9. Responda e documente em **português**. Código, nomes de API e identificadores em **inglês**.

---

## 3. Regras inegociáveis

1. **O projeto principal é a fonte de verdade do negócio.** Esta extensão não recalcula preço, não altera pedido e não decide status.
2. **Contrato de webhook compatível com o Brocados Lanches.** Mudanças no payload/rota devem ser aditivas e compatíveis quando possível; quebra exige alinhamento explícito.
3. **Sem segredos no repositório.** `session.db`, `.env` e credenciais nunca são commitados.
4. **Sem PII em log.** Não logar token, corpo completo do webhook, telefone completo desnecessário ou conteúdo sensível além do mínimo operacional. Quando precisar correlacionar, prefira identificadores não sensíveis.
5. **Falha de integração não corrompe estado local.** Erros devem ser mapeados com clareza (HTTP e logs) e sem efeitos colaterais inesperados.
6. **Segurança por padrão.** Bind não-loopback exige token; token comparado em tempo constante; corpo limitado.
7. **Dinheiro não é responsabilidade desta extensão.** Se algum valor monetário aparecer, trate como dado opaco vindo do projeto principal; não calcular/reinterpretar.
8. **Código sem teste não entra.** Todo comportamento novo ou corrigido tem teste automatizado.

---

## 4. Padrões herdados do Brocados Lanches

Use o `brocados-lanches` como referência para consistência do ecossistema, adaptando ao porte deste serviço:

- **Makefile como contrato de entrada** (`fmt`, `fmt-check`, `lint`, `test`, `build`, `docs-check`).
- **Documentação versionada em `docs/`**, com ADRs para decisões técnicas.
- **Commits claros e objetivos**, preferencialmente Conventional Commits.
- **Validação de docs/qualidade no pre-commit e no CI**.
- **Nomes e organização previsíveis** (arquivos Go em `snake_case.go`, pacotes curtos, docs em Markdown).
- **Tratamento de erro explícito** (erros sentinela quando útil, mapeamento centralizado para HTTP).
- **Simplicidade operacional**: uma extensão pequena, sem abstrações desnecessárias.

Adapte, não copie cegamente: o `brocados-lanches` é um monorepo fullstack; aqui mantemos apenas o que faz sentido para um serviço Go local.

---

## 5. Stack decidida

| Camada | Decisão | Observações |
| --- | --- | --- |
| Linguagem | Go | Versão conforme `go.mod` |
| HTTP | `net/http` | Servidor simples com timeouts e shutdown gracioso |
| WhatsApp | `go.mau.fi/whatsmeow` | Sessão WhatsApp Web; não é API oficial |
| Persistência local | SQLite (`modernc.org/sqlite`) | Sessão do WhatsApp; sem CGO |
| Logs | `log/slog` | JSON/text handler conforme config |
| Testes | `testing` + `httptest` | Sem dependência de WhatsApp real nos testes |

Não troque a stack sem decisão explícita.

---

## 6. Estrutura do repositório

```text
brocados-extensao/
├── AGENTS.md
├── README.md
├── Makefile
├── .env.example
├── .githooks/pre-commit
├── .github/workflows/ci.yml
├── docs/
│   ├── README.md
│   ├── USO.md
│   ├── IMPLEMENTACAO.md
│   ├── REVIEW.md
│   └── adr/
├── examples/
├── scripts/
├── internal/
│   ├── config/      # flags/env/validação
│   ├── webhook/     # transporte HTTP e handlers
│   ├── whatsapp/    # cliente de integração WhatsApp
│   ├── printing/    # config/provider/service de impressão
│   └── phone/       # normalização/validação de telefone
├── main.go          # CLI, composição e ciclo de vida
└── printer_cli.go   # comandos CLI de impressora
```

**Nomes:** pastas em `kebab-case`; arquivos Go em `snake_case.go`; pacotes Go curtos e minúsculos.

**Evolução esperada:** novas integrações devem ganhar pacote próprio em `internal/` (ex.: `internal/printing`) e exposição HTTP clara no `internal/webhook`, mantendo configuração e testes junto da feature.

---

## 7. Comandos

O `Makefile` é o contrato de entrada.

| Comando | Efeito |
|---|---|
| `make setup` | Baixa dependências Go |
| `make fmt` | Formata código Go |
| `make fmt-check` | Verifica formatação sem alterar arquivos |
| `make lint` | Roda `go vet` (ou `golangci-lint` se disponível) |
| `make test` | Roda testes (`go test ./... -race`) |
| `make build` | Compila o binário |
| `make docs-check` | Valida links relativos da documentação |
| `make test-docs` | Testa o validador de documentação |
| `make check` | Roda docs + fmt-check + lint + test |

---

## 8. Convenções de código Go

- `main.go` só compõe dependências, config, sinalização e shutdown.
- Handler HTTP não fala direto com a API externa quando houver lógica de orquestração; prefira interfaces pequenas (`Sender`, etc.) para teste.
- `internal/config` valida tudo no startup (fail fast).
- Erros são retornados com contexto (`fmt.Errorf("...: %w", err)`); use sentinelas quando o mapeamento HTTP depender do tipo.
- Mapeamento erro → status HTTP fica centralizado.
- Não usar `panic` para fluxo normal.
- Não usar `init()` com efeito colateral.
- Logs com `log/slog`, sem PII/segredos.

### HTTP

- Limitar tamanho do corpo.
- Definir timeouts de leitura/escrita/idle.
- Validar método, rota, content type e payload.
- Respostas JSON consistentes.
- `401` sem token quando autenticação exigida; `503` quando integração não pronta.

---

## 9. Testes

- Todo comportamento novo/corrigido precisa de teste.
- Handlers HTTP: `httptest` com dependências falsas.
- Config: cobrir defaults, env, precedência de flags e validações.
- Utilitários (telefone, payload, mapeamentos): testes de tabela.
- Não depender de WhatsApp real, dispositivo real ou rede externa.

Antes de concluir: `make fmt-check`, `make lint`, `make test` e `make docs-check` (ou `make check`).

---

## 10. Documentação e ADRs

- `README.md`: visão geral, setup, execução e integração.
- `docs/USO.md`: guia operacional.
- `docs/IMPLEMENTACAO.md`: detalhes técnicos.
- `docs/adr/`: decisões arquiteturais relevantes.
- Mudou contrato, rota, env var, payload ou comportamento: atualizar docs no mesmo commit.

---

## 11. Segurança e operação

- Sessão WhatsApp (`*.db`) é sensível e local.
- Exposição fora de loopback exige token.
- Não registrar payloads com dados pessoais em log permanente.
- Preferir operação local/same-host com o projeto principal quando possível.
- Manter compatibilidade de env vars legadas quando a mudança for simples e segura.

---

## 12. Commits

- Mensagens curtas e descritivas, preferencialmente Conventional Commits (`feat:`, `fix:`, `docs:`, `test:`, `refactor:`, `chore:`).
- Não commitar binários, `session.db`, `.env` ou artefatos locais.
- Não fazer push force sem solicitação explícita.
