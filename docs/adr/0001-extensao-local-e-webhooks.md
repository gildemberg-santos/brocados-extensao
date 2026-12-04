# ADR 0001 — Extensão local separada, conectada por webhooks

- **Status:** Aceita
- **Data:** 04/12/2026
- **Decisores:** produto e engenharia
- **Relacionados:** [README](../../README.md), [AGENTS](../../AGENTS.md), [Implementação](../IMPLEMENTACAO.md)

## Contexto

O `brocados-lanches` é o projeto principal e concentra as regras de negócio de pedidos. Algumas capacidades precisam rodar localmente (ex.: envio por WhatsApp Web e, futuramente, controle de impressão), mas não devem acoplar dependências locais/device-specific ao backend principal.

O projeto principal já possui integração de webhook para eventos de pedido (D-042/D-046 no `brocados-lanches`), enviando payloads para uma URL configurável.

## Decisão

1. Criar um projeto separado: `brocados-extensao`.
2. Conectar os projetos por webhook HTTP: o `brocados-lanches` dispara eventos; a extensão executa integrações locais.
3. Manter o contrato compatível com o payload atual do Brocados Lanches (`number`, `storeNumber`, `message`) na integração WhatsApp.
4. Evoluir por integrações independentes em `internal/<integracao>`, com rotas/handlers próprios no servidor HTTP.
5. Priorizar segurança por padrão: bind loopback por padrão, token obrigatório fora de loopback, sem segredos no repositório, sem PII em logs.

## Alternativas consideradas

| Alternativa | Motivo para não adotar agora |
| --- | --- |
| Implementar WhatsApp/impressão dentro do `brocados-lanches` | Acopla dependência local/device ao backend principal e aumenta risco operacional |
| Acoplamento por banco de dados compartilhado | Aumenta acoplamento e superfície de falha entre sistemas |
| Fila/mensageria externa | Complexidade desnecessária para o porte atual |

## Consequências

Positivas:

- separação clara de responsabilidades;
- projeto principal permanece focado em negócio/persistência;
- extensão pode evoluir com integrações locais sem mudar o domínio do pedido;
- contrato simples de integrar e testar.

Negativas:

- mais um serviço para operar;
- necessidade de versionar contrato de webhook;
- retries exigem cuidado por ausência de idempotência.

Mitigações:

- documentação e ADRs no mesmo commit de mudanças de contrato;
- testes automatizados por handler/integração;
- logs operacionais sem PII;
- configuração por env vars com compatibilidade legada quando seguro.

## Referências

- `brocados-lanches` — D-042/D-046 (webhook de eventos de pedido)
- `brocados-lanches` — padrões de AGENTS/Makefile/docs/CI
