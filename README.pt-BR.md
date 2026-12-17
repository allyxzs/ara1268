<p align="center"><img src="assets/demo.gif" alt="ARA 1268 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1268 logo" width="120"></p>

# ARA 1268 — Assistente de Equipes

**Tarefas repetitivas de equipes nos trilhos — escalas, lembretes e candidatas à automação, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1268/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1268 organiza tarefas repetitivas de equipes: a partir de frequência, última execução e minutos por execução, calcula o que está atrasado, vence hoje ou está por vir, a carga mensal de tempo e quais tarefas são candidatas à automação (30+ minutos por execução).

- Linha do tempo de lembretes
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1268](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1268 demo
./bin/ara1268 planejar exemplo/tarefas.json
./bin/ara1268 grafico assets/grafico.svg
./bin/ara1268 serve   # http://127.0.0.1:12680
make check
```

## Demo determinística

```text
ARA 1268 — Team Assistant (demo, 2026-12-17)
- Weekly report          Ops      due  -2d  overdue    192.9 min/month
- Reminder digest        Support  due  +0d  due_today  450.0 min/month
- Shift schedule         People   due  +2d  upcoming   192.9 min/month
- Onboarding checklist   People   due  +4d  upcoming   171.4 min/month
- Invoice check          Finance  due +20d  upcoming    60.0 min/month
1 overdue · 2 due within 2 days · 17.8 h/month · 4 automation candidates
```

## Exemplo de entrada

[`exemplo/tarefas.json`](exemplo/tarefas.json) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1268","porta":12680}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/planejar` | análise principal (corpo JSON) |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Um planejador local e organizador de lembretes. Não envia mensagens, não altera calendários nem automatiza nada sozinho; escalas e decisões sobre pessoas continuam suas.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
