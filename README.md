# Consciousness and Machines Explainer · ara2068

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Walk the maze of tests before claiming a mind.

Machine consciousness claims and tests explainer: score behaviour, self-report, architecture and learning against mimicry risk.

## What it does

A local-first Go agent (standard library only, zero dependencies) with a dark premium dashboard — mind test maze, accent `#e879f9` — in English, Portuguese and Spanish. It scores six dimensions (0–5, weighted; the risk dimension is inverted) into a 0–100 index with a band, strongest drivers and next actions:

- **Flexible behaviour** (4/5 in the demo)
- **Coherent self-report** (3/5 in the demo)
- **Brain-like architecture** (2/5 in the demo)
- **Open-ended learning** (3/5 in the demo)
- **Embodiment and senses** (1/5 in the demo)
- **Mimicry risk** (5/5 in the demo, risk)

## Deterministic demo

```text
ara2068 Consciousness and Machines Explainer — demo (fictional, 2026-12-18)
- Flexible behaviour: 4/5
- Coherent self-report: 3/5
- Brain-like architecture: 2/5
- Open-ended learning: 3/5
- Embodiment and senses: 1/5
- Mimicry risk: 5/5 (risk)
Index: 40.0/100 — Interesting, far from settled
Next actions:
- Reduce mimicry risk with explicit safeguards and review.
- Strengthen embodiment and senses before relying on this scenario.
- Strengthen brain-like architecture before relying on this scenario.
Note: No test here detects consciousness. Philosophy and neuroscience disagree on criteria; treat every claim, including this score, with caution.
```

![print](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## Run it

```sh
./bin/ara2068 demo
./bin/ara2068 assess exemplo/cenario.json
./bin/ara2068 grafico assets/grafico.svg   # TypeScript agents print the SVG to stdout
./bin/ara2068 serve   # http://127.0.0.1:20680
./bin/ara2068 --version
make check
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara2068","porta":20680}`
- `GET /api/demo` → deterministic demo result as JSON
- `POST /api/assess` with `{"values":{...0-5 per dimension...}}` → score, band, drivers, recommendation codes

## Tests

`make check` runs the test suite (including trilingual UI/README checks), verifies `assets/grafico.svg` byte-for-byte against the `grafico` command, and runs the demo and the example assessment.

## Privacy

Binds only to `127.0.0.1:20680`. No external network, no CDN, no telemetry, no accounts. Your inputs never leave this machine.

## Honest limits

No test here detects consciousness. Philosophy and neuroscience disagree on criteria; treat every claim, including this score, with caution. The index is a transparent weighted average of your own 0–5 judgements — garbage in, garbage out. Demo data is fictional and fixed (2026-12-18).

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
