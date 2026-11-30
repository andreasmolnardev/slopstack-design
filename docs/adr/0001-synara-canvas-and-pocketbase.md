# ADR-0001: Go/PocketBase Backend with Synara-Derived Canvas Model

- **Status**: Accepted
- **Date**: 2026-11-30

## Context

Slopstack Design needs a lightweight, self-hostable visual design workspace where coding agents can create and iterate on UI proposals via MCP and humans can inspect, edit, compare variants, answer structured questions, and approve designs.

## Decision

1. **Keep Go + embedded PocketBase (`apps/server`) and React + Vite (`apps/web`)**: Preserves single-binary self-hosting, built-in user auth, SQLite persistence, and alignment with the Slopstack ecosystem.
2. **Adopt Synara IDE's MIT-licensed frame + layer-tree canvas model**: Represent each frame as an explicit rectangle (`x`, `y`, `width`, `height`, `style`) containing a flat-indexed `DesignLayerTree` (`roots`, `nodes` of `element` or `text`) rather than building a heavy vector-graphics engine.
3. **Expose two MCP tiers**: High-level workflow tools (`create_mockup`, `update_mockup`, `create_variant`, `ask_design_question`, `get_design_feedback`, `get_approved_design`) layered over low-level canvas operations (`canvas_list_frames`, `canvas_upsert_frame`, `canvas_patch_layer`, `canvas_delete_frame`).

## Consequences

- Agents can construct and patch real HTML/CSS-like UI layouts deterministically over MCP.
- MIT license attribution for Synara IDE (`T3 Tools Inc.` and `Emanuele Di Pietro`) must be retained in `THIRD_PARTY_NOTICES.md`.
- Target application repositories remain the single source of truth after implementation.
