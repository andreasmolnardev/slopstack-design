# Slopstack Design — Agent Instructions

This repository implements **Slopstack Design**, a lightweight, self-hosted, agent-first visual design workspace. Code in target application repositories remains the single source of truth.

## Project Knowledge (Load Progressively)

Consult these documents only when relevant to your task:

- [GLOSSARY.md](./GLOSSARY.md) — Canonical domain terminology (pure domain language). Consult when naming features, APIs, MCP tools, or UI concepts.
- [ARCHITECTURE.md](./ARCHITECTURE.md) — System architecture, module layout, SQLite schema mappings, REST/MCP contracts, and deployment. Consult before changing backend routes, migrations, or frontend structure.
- [DESIGN.md](./DESIGN.md) — Visual identity, tokens, and Unslop UI conventions. Consult before modifying any frontend UI or styling.
- [docs/adr/](./docs/adr/) — Architectural Decision Records for significant trade-offs.
- [plans/active/](./plans/active/) and [plans/archive/](./plans/archive/) — Git-tracked implementation plans.

## Build, Dev, and Test Commands

- **Install dependencies**: `pnpm install`
- **Dev (server + web)**: `pnpm dev` (PocketBase on `:8090`, Vite dev server proxying `/api` and `/mcp`)
- **Build web**: `pnpm --filter @slopstack/design-web build`
- **Build full binary + web**: `pnpm build`
- **Backend tests**: `cd apps/server && go test ./...`
- **Docker (local dev)**: `docker compose -f docker-compose.dev.yaml up --build`
- **Docker (prod)**: `docker compose -f docker-compose.yaml up -d`

## Conventions

- Keep `GLOSSARY.md` free of file paths, package names, and raw table names (put those in `ARCHITECTURE.md`).
- Retain MIT attribution in `THIRD_PARTY_NOTICES.md` for Synara-derived canvas models and editor patterns.
- Follow `DESIGN.md` strictly: minimal, flat, functional UI; no glow gradients, gratuitous nested cards, or decorative motion.
