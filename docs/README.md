# Documentação — Brocados Extensão

Índice da documentação técnica e operacional do `brocados-extensao`.

## Contexto

- Projeto principal de referência: `brocados-lanches` (regras de negócio e padrões do ecossistema).
- Este projeto: extensão local para integrações por webhook.

## Documentos

| Documento | Conteúdo |
| --- | --- |
| [USO.md](USO.md) | Guia de uso e operação da extensão |
| [IMPLEMENTACAO.md](IMPLEMENTACAO.md) | Detalhes internos de implementação |
| [REVIEW.md](REVIEW.md) | Notas de revisão técnica |
| [adr/README.md](adr/README.md) | Índice de decisões arquiteturais |

## Regras

- Mudou contrato, rota, env var, payload ou comportamento: atualizar docs no mesmo commit.
- Decisão técnica relevante: registrar ADR em `adr/`.
- Links relativos devem ser válidos (`make docs-check`).
