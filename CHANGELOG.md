# Changelog

## 1.0.0 — 2026-12-16

- Lançamento do ARA 178 — Casa & Manutenção (Go, só biblioteca padrão),
  família 1xx de Fundamentos & Aprendizado.
- Checklist preventivo por cômodo (cozinha, banheiro, sala, quarto, área
  de serviço e casa toda): 21 tarefas com frequência, dica prática e nível
  básico/profissional.
- Avaliação a partir de JSON com datas da última execução: nota da casa e
  por cômodo (0–100), situações (em dia, vence logo, vencida, nunca feita)
  e as 5 urgências ordenadas.
- Diagnóstico guiado de 9 sintomas com gravidade, passo a passo seguro e
  critério para chamar profissional; eletricidade, gás e estrutura sempre
  marcados como profissional (gás = emergência).
- UI grafite/âmbar em `127.0.0.1:1780`: planta da casa clicável como herói,
  checklist interativo que recalcula via API e aba de diagnóstico; API com
  `/api/health`, `/api/demo`, `/api/avaliar` e `/api/diagnosticar`.
- CLI `demo`, `avaliar`, `diagnosticar`, `sintomas`, `serve`, `grafico`,
  `--version` e `help`; gráfico SVG (nota por cômodo) gerado pelo próprio
  código, determinístico byte a byte.
