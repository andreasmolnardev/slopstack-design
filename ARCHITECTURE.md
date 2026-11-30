# Architecture

## Overview

Slopstack Design is a self-hosted web application and MCP server built with a **Go + embedded PocketBase** backend (`apps/server`) and a **React + TypeScript + Vite** frontend (`apps/web`).

The canvas document model and interactive editing experience are derived from Synara IDE's MIT-licensed frame/layer-tree design canvas (see `THIRD_PARTY_NOTICES.md`).

## Directory Structure

- `apps/server/` — Go + PocketBase server binary.
  - `main.go` — Server bootstrap, route registration, static SPA serving.
  - `pb_migrations/` — SQLite schema migrations.
  - `internal/app/design_mcp.go` — Core MCP JSON-RPC 2.0 endpoint (`POST /mcp`) and project/session/proposal/review REST routes.
  - `internal/app/canvas_routes.go` — REST routes for canvases, revisions, design questions, settings, and MCP config.
  - `internal/app/canvas_mcp.go` — High-level workflow MCP tools (`create_mockup`, `update_mockup`, `create_variant`, `ask_design_question`, `get_design_feedback`, `get_approved_design`) and low-level canvas MCP tools (`canvas_list_frames`, `canvas_upsert_frame`, `canvas_patch_layer`, `canvas_delete_frame`).
- `apps/web/` — React + Vite SPA.
  - `src/canvas/` — Synara-compatible canvas types (`types.ts`), immutable layer-tree operations (`layerOps.ts`), and typed REST client (`api.ts`).
  - `src/components/HomeScreen.tsx` — Area A: Project creation, recent workspaces, and session management.
  - `src/components/editor/` — Area B: Interactive canvas editor (`CanvasEditor.tsx`, `LayersPanel.tsx`, `CanvasViewport.tsx`, `InspectorPanel.tsx`).
  - `src/components/SettingsView.tsx` — Area C: Account, MCP, Connectors, General, and Projects settings.
  - `src/App.tsx`, `src/main.tsx`, `src/style.css` — PocketBase auth shell, top navigation, and flat design-system CSS.
- `docs/` — Style guide, pilot specs, templates, and ADRs (`docs/adr/`).
- `plans/` — Git-tracked implementation plans (`active/` and `archive/`).

## Persistence (SQLite via PocketBase)

- `users` — PocketBase auth collection for human reviewers and agent bearer tokens.
- `design_projects`, `design_project_members` — Registered repositories, design-system metadata, and `editor`/`reviewer` roles.
- `design_sessions`, `design_proposals`, `design_reviews` — Review sessions, submitted proposals, and structured decisions.
- `design_canvases`, `design_canvas_revisions` — Synara-compatible frame/layer-tree documents and immutable agent/user revision snapshots.
- `design_questions` — Structured agent-to-user questions and recorded answers.
- `design_settings` — Per-user general preferences and connector configurations.

## Boundaries & Security

- All `/api/design/*` and `/mcp` endpoints require a valid PocketBase `users` bearer token (`apis.RequireAuth("users")`).
- Every read and write checks project ownership or `design_project_members` membership (`editor` required for mutations).
- Code in target application repositories remains the single source of truth; Slopstack Design stores proposals, visual layouts, and decisions only.

## Deployment

- Multi-stage `Dockerfile` builds `apps/web/dist` and embeds/serves it alongside the static Go binary.
- `docker-compose.dev.yaml` builds locally; `docker-compose.yaml` pulls multi-arch (`linux/amd64`, `linux/arm64`) images published to GHCR by `.github/workflows/publish-container.yml`.
