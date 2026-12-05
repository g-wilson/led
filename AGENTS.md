# Agent notes

Read README.md for what this repo is and how to run it.

## Where code belongs

Code lives in either `internal/` or `clock/`. The test: if a different display app using the same data could reuse it, it goes in `internal/`. If it decides what appears on this display, or how, it goes in `clock/`.

- `internal/` holds display-agnostic building blocks: API clients (`homeassistant`, `tomorrowio`, `airmatters`), agents that own and publish state (`weather`, `diagnostics`, `hasensors`, `hamediaplayer`, `airmatters`, `calendar`), and generic utilities (`framestreamer`, `windowrenderer`, `huegradient`).
- `clock/` holds the clock app: pages, rotation rules, the scheduler, fonts and drawing helpers, the read-only state view pages receive, and start-up wiring that turns config into agents.
- `internal/` packages never import `clock/`. Agents know nothing about pages, layout or the matrix size.
- `cmd/` entrypoints only load config, build the renderer and connect it to an output. They hold no page or agent logic.
