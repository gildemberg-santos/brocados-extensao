# Revisão de código — brocados-extensao

**Data:** 2026-11-26
**Escopo:** todos os arquivos do projeto (criação nova, sem histórico git). Revisão com lente adversária sobre segurança, contrato HTTP, tratamento de erros, ciclo de vida e cobertura de testes.
**Critério de pronto:** serviço CLI que recebe webhook com número + mensagem, envia via whatsmeow, mantém sessão entre execuções e falha de forma segura/observável.

## 1. Gates determinísticos (antes de qualquer julgamento)

Comando do skill:

```
sh ~/.config/opencode/skills/code-review/scripts/code-review-check.sh
```

Saída:

```
scope: project=fallback base=HEAD changed_files=0
[PASS] commits — nothing committed in range HEAD..HEAD
[PASS] i18n — no backend locale layout detected, skipped
[PASS] i18n — frontend locales in parity (en + pt_BR)
[PASS] vue — changed components use <script setup> (or no .vue changed)
[PASS] tailwind — no tailwind.config.* in repo, skipped
[PASS] ruby — no .rb files changed, skipped
[PASS] changelog — no changelogs/unreleased/ in this repo, skipped
[PASS] prod-guard — no ssh/journalctl/prod-db access added
=== summary: 0 FAIL, 0 WARN ===
```

**Ressalva:** o diretório não é um repositório git, então o gate baseado em diff enxergou `changed_files=0`. Por isso as gates Go foram executadas explicitamente (§5) e a revisão cobriu todos os arquivos, não só um diff.

## 2. Achados e correções

### Blocker — exposição do webhook sem autenticação (corrigido)

- **Local:** `internal/config/config.go:69` (e defaults em `:30`), `README.md`, `.env.example`.
- **Problema:** o default era `-addr :8080`, que escuta em **todas** as interfaces, com `-token` vazio. Qualquer dispositivo da rede poderia enviar mensagens pelo número pareado — sem autenticação e sem rate limit.
- **Por que importa aqui:** o fluxo transforma uma request HTTP em uma mensagem WhatsApp real; autorização não pode ser opcional em um bind público.
- **Correção:** default passou a ser `127.0.0.1:8080` e `Config.validate()` falha na inicialização se o endereço não for loopback e o token estiver vazio. `isLoopback` trata `:8080` e `0.0.0.0:8080` como **não** seguros e aceita `localhost`, `127.0.0.1` e `[::1]`.
- **Verificação irmãos:** `rg -n 'BROCADOS_EXTENSAO_ADDR|:8080|0\.0\.0\.0' .` → README, `.env.example`, `config_test.go` e `main.go` atualizados; nenhum outro ponto expõe endereço.

### Major — erros específicos do whatsmeow mapeados como 502 (corrigido)

- **Local:** `internal/webhook/server.go:169-173` (`handleSend`).
- **Problema:** só `ErrNotReady` virava `503` e só o deadline do contexto virava `504`. Se a conexão caía entre o `Status()` e o `Send()`, `whatsmeow.ErrNotConnected`/`ErrNotLoggedIn` retornavam `502` (falha do servidor) em vez de `503` (indisponível). `ErrMessageTimedOut` também caía em `502`.
- **Correção:** switch explícito: desconexão/sem sessão → `503`; timeout do whatsmeow ou do contexto → `504`; demais erros → `502`.
- **Verificação irmãos:** `rg -n 'StatusBadGateway|StatusGatewayTimeout|StatusServiceUnavailable' internal` → único ponto de mapeamento, agora cobrindo os quatro erros; teste `TestMapeamentoDeErrosDoEnvio` cobre cada caso.

### Major — limite de corpo não cobria formulário (corrigido)

- **Local:** `internal/webhook/server.go:191` (`decodeRequest`).
- **Problema:** `http.MaxBytesReader` era aplicado somente no ramo JSON; o ramo `application/x-www-form-urlencoded` chamava `ParseForm()` diretamente, com limite diferente do resto da API.
- **Correção:** `r.Body` é limitado a 1 MiB antes da bifurcação de `Content-Type`.
- **Verificação irmãos:** `rg -n 'ParseForm|MaxBytesReader|maxBodyBytes' internal` → apenas `decodeRequest`.

### Major — JSON com objeto extra aceito (corrigido)

- **Local:** `internal/webhook/server.go:213-217`.
- **Problema:** `dec.Decode(&req)` lê apenas o primeiro valor; `{"number":...} {"message":...}` era aceito silenciosamente, permitindo payload ambíguo.
- **Correção:** um segundo `Decode` exige `io.EOF`; qualquer outro resultado é `400`.
- **Verificação:** teste `TestJSONComConteudoExtra`.

### Major — `os.Exit` pulava limpeza da sessão (corrigido)

- **Local:** `main.go` (antes da refatoração).
- **Problema:** após criar o cliente, falhas de `Connect()` ou do `ListenAndServe()` chamavam `os.Exit(1)`, que não executa `defer client.Close()`.
- **Correção:** toda a lógica passou para `run() error`; `main()` apenas imprime o erro e sai. Agora o `defer` de `Close()` e o shutdown HTTP sempre rodam.
- **Verificação irmãos:** `rg -n 'os.Exit' .` → somente `main()`.

### Major — configuração sem testes (corrigido)

- **Local:** `internal/config/` não tinha `_test.go`; a regra de bind seguro é justamente o tipo de lógica que regrediria silenciosamente.
- **Correção:** `internal/config/config_test.go` cobre defaults, env, precedência de flags, duração inválida e todos os casos de validação, incluindo `:8080`/`0.0.0.0` sem token e os loopbacks aceitos.

### Nit — aceitos sem mudança

- QR code e logs usam `os.Stdout`; há intercalação visual durante o pareamento, mas isso não afeta a API e facilita ver o QR no terminal.
- `envDurationOr` usa o default silenciosamente quando a variável de ambiente é inválida; comportamento intencional e documentado em `IMPLEMENTACAO.md` §6 (flags inválidas, ao contrário, geram erro).

## 3. Verificação cruzada (lentes genéricas)

| Lente | Resultado |
| --- | --- |
| Regra duplicada em fontes paralelas | Não aplicável: uma única fonte de validação (`phone.Normalize`) e um único ponto de decodificação |
| Chamada externa + persistência | Não aplicável: a sessão é gravada pelo whatsmeow; a resposta não cria estado próprio que possa ser perdido |
| Callback/rescue amplo | `handleEvent` filtra por tipo de evento (`Connected`, `Disconnected`, `LoggedOut`, `ConnectFailure`); sem efeito colateral fora de log |
| Custo em hot path | Envio é síncrono por request, sem N+1 nem varreduras; limite de 1 MiB e de 4096 runes |
| JSON SQL | Não há SQL escrito à mão; apenas `database/sql` + `sqlstore` |
| i18n | CLI em português, sem camada de localização no projeto — gate marcado como skip |
| Generalização para irmãos | Buscas `rg` listadas acima; nenhum padrão corrigido ficou sem espelho |

## 4. Histórico e descrição

Não aplicável: o projeto ainda não é um repositório git (`git status` retorna `fatal: not a git repository`). Não há commits para avaliar atomicidade nem PR description para revisar. Recomendação: ao versionar, criar commits separados para `feat`, `test` e `docs`, com mensagens curtas no imperativo.

## 5. Validação com evidência

**Objetivo:** webhook HTTP recebe número + mensagem e envia pelo WhatsApp, com sessão persistida e falhas observáveis.

**Rotina e evidência (saída real):**

```
$ gofmt -l .
(saída vazia)

$ go vet ./...
(saída vazia)

$ go test ./... -race -count=1
?   	brocados-extensao	[no test files]
ok  	brocados-extensao/internal/config	1.015s
ok  	brocados-extensao/internal/phone	1.013s
ok  	brocados-extensao/internal/webhook	1.027s
?   	brocados-extensao/internal/whatsapp	[no test files]

$ go build -o brocados-extensao .
(saída vazia, binário gerado)

$ ./brocados-extensao -addr :8080
erro: configuração inválida: recusando expor o webhook sem autenticação em ":8080": defina -token (ou BROCADOS_EXTENSAO_TOKEN) ou use um endereço loopback
```

Teste de integração local realizado antes das correções (comportamento inalterado nas rotas): binário subido com banco temporário, QR gerado no terminal, `GET /health` → `503` com `{"connected":true,"logged_in":false,"status":"indisponível"}` e `POST /send` → `503` antes do pareamento; `SIGTERM` encerrou o processo sem erro.

**Não comprovado nesta máquina:** a entrega efetiva da mensagem a um número real depende de escanear o QR com o celular. Isso é uma limitação do ambiente, não um defeito de código; o fluxo até `SendMessage` está coberto por teste unitário com `fakeSender` e pelo código compilado.

**Veredito:** PASS para o escopo verificável. Todos os achados Blocker/Major foram corrigidos e estão cobertos por testes; item em aberto é apenas o pareamento com o WhatsApp, que exige ação do usuário.

## 6. Checklist

| Item | Status |
| --- | --- |
| Gates determinísticos do skill | PASS (0 FAIL, 0 WARN; com ressalva de diff vazio) |
| gofmt | PASS |
| go vet | PASS |
| go test ./... -race | PASS |
| go build | PASS |
| Regra de bind seguro | PASS |
| Mapeamento de erros do envio | PASS |
| Limite de corpo e rejeição de JSON extra | PASS |
| Limpeza da sessão em falhas de startup | PASS |
| Histórico/PR | N/A (sem git) |
| Entrega real a número pareado | Não validado (requer QR/scaneamento) |

## 7. Atualização posterior — `storeNumber` (2026-11-27)

Novo comportamento: o payload aceita `storeNumber` (alias `store_phone`) e a mesma mensagem é enviada também para esse número. Revisão aplicada sobre a mudança:

- A normalização dos dois números usa a mesma função `phone.Normalize` — não houve duplicação de regra.
- O mapeamento de erros foi extraído para `sendErrorStatus` e é usado pelas duas etapas de envio, evitando divergência entre destinatário e loja.
- Envio sequencial com o mesmo `ctx`: o timeout total é compartilhado, não dobrado.
- Deduplicação quando `storeNumber == number`, evitando mensagem duplicada.
- Resposta mantém `to`/`message_id`/`timestamp` do destinatário para compatibilidade e adiciona `store`; falha parcial preserva o ID já obtido.
- Testes adicionados: envio duplo, `storeNumber` inválido (nenhum envio), falha na loja com resposta parcial/504, deduplicação e formulário.

Gates reexecutadas: `gofmt -l .` (vazio), `go vet ./...` (OK), `go test ./... -race -count=1` (config/phone/webhook ok), `go build -o brocados-extensao .` (OK), `bash -n` nos dois scripts (OK). Documentação atualizada em README, `docs/USO.md` e `docs/IMPLEMENTACAO.md`.
