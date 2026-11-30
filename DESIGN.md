# Design System (`DESIGN.md`)

Slopstack Design follows the **Unslop** visual philosophy: minimal, flat, functional, and high-density.

## Core Principles

- **Flat & crisp**: Use 1px hairline borders and subtle surface contrast instead of drop shadows, glows, or glassmorphism.
- **Restrained palette**: Neutral zinc/slate surfaces (`#0f1115` / `#161920` or clean light `#ffffff` / `#f8f9fb` surfaces) with a single restrained accent color (`#2563eb`) for primary actions and active selection outlines.
- **Clear hierarchy**: Consistent, compact typography (`12px–14px` body/controls, `16px–20px` section headings, monospace for IDs, coordinates, and MCP snippets).
- **Functional density**: Favor compact toolbars, 3-pane editor layout (Layers | Infinite Canvas | Inspector), and scannable tables/lists over spacious marketing layouts.
- **Reuse before inventing**: Align with shadcn-style component conventions and the target repository's existing tokens.

## Avoid

- Gratuitous nested cards and bento grids
- Glow gradients, neon borders, and decorative shadows
- Oversized hero headings
- Excessively rounded pill buttons (`border-radius: 6px` max for standard controls)
- Icons on every label or gratuitous motion
