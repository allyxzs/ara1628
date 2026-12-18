<p align="center"><img src="assets/demo.gif" alt="ARA 1628 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1628 logo" width="120"></p>

# ARA 1628 — Diário do Microscópio

**Cada lâmina, cada objetiva, cada minuto na ocular.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1628/actions/workflows/ci.yml/badge.svg)

## O que faz

ARA 1628 registra sessões de microscópio: ampliação da objetiva e da ocular, ampliação total calculada por lâmina, minutos observados, configuração mais forte e classes de ampliação.

- microscope stage dial — dark premium dashboard, glass cards, neon accent #818cf8
- Inputs: Objetiva, Ocular, Minutos
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interface

![ARA 1628](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1628 demo
./bin/ara1628 sessions exemplo/exemplo.json
./bin/ara1628 grafico assets/grafico.svg
./bin/ara1628 serve   # http://127.0.0.1:16280
make check
```

## Demo determinística

```text
ARA 1628 — Diário do Microscópio (demo, 2026-12-18)
- Onion cells           400.00 x     alta ampliação
- Pond water            100.00 x     ampliação média
- Leaf surface           40.00 x     varredura
- Fabric fibers         200.00 x     ampliação média
- Crystal slide        1000.00 x     alta ampliação
5 registros · média 348.00 · maior Crystal slide · menor Leaf surface
```

## Exemplo de entrada

[`exemplo/exemplo.json`](exemplo/exemplo.json) — Dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1628","porta":16280}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/sessions` | analyze `{"items":[...]}` |

## Testes

```bash
make check
```

## Privacidade

Roda só em 127.0.0.1; seus dados nunca saem desta máquina. Sem telemetria, sem CDN, sem contas.

## Limites honestos

Diário de hobby — a ampliação é apenas óptica; não identifica amostras nem substitui análise laboratorial.

MIT · Copyright (c) 2026 allyxzs
