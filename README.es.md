<p align="center"><img src="assets/demo.gif" alt="ARA 1628 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1628 logo" width="120"></p>

# ARA 1628 — Diario del Microscopio

**Cada portaobjetos, cada objetivo, cada minuto en el ocular.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1628/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1628 registra sesiones de microscopio: aumento del objetivo y del ocular, aumento total calculado por portaobjetos, minutos observados, configuración más fuerte y clases de aumento.

- microscope stage dial — dark premium dashboard, glass cards, neon accent #818cf8
- Inputs: Objetivo, Ocular, Minutos
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interfaz

![ARA 1628](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1628 demo
./bin/ara1628 sessions exemplo/exemplo.json
./bin/ara1628 grafico assets/grafico.svg
./bin/ara1628 serve   # http://127.0.0.1:16280
make check
```

## Demo determinista

```text
ARA 1628 — Diario del Microscopio (demo, 2026-12-18)
- Onion cells           400.00 x     alto aumento
- Pond water            100.00 x     aumento medio
- Leaf surface           40.00 x     exploración
- Fabric fibers         200.00 x     aumento medio
- Crystal slide        1000.00 x     alto aumento
5 registros · promedio 348.00 · mayor Crystal slide · menor Leaf surface
```

## Ejemplo de entrada

[`exemplo/exemplo.json`](exemplo/exemplo.json) — Datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1628","porta":16280}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/sessions` | analyze `{"items":[...]}` |

## Pruebas

```bash
make check
```

## Privacidad

Se ejecuta solo en 127.0.0.1; tus datos nunca salen de esta máquina. Sin telemetría, sin CDN, sin cuentas.

## Límites honestos

Diario de afición — el aumento es solo óptico; no identifica muestras ni sustituye el análisis de laboratorio.

MIT · Copyright (c) 2026 allyxzs
