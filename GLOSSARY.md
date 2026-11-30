# Glossary

Canonical domain terminology for **Slopstack Design**. Use these terms consistently across discussions, specifications, UI copy, and code.

- **Project**: A registered application codebase (such as Taskboard or PiggyBudget) connected to Slopstack Design, carrying its repository link, design-system metadata, and team membership.
- **Design Session**: A scoped design effort within a Project (for example, redesigning a dashboard or adding a new view) that groups Canvases, Variants, Proposals, and Design Questions under a lifecycle status.
- **Canvas**: An editable visual workspace belonging to a Design Session, containing one or more positioned Frames and a Viewport camera state.
- **Frame**: A bounded design surface on a Canvas (such as a Desktop or Mobile screen) with explicit dimensions, position, and a nested Layer tree.
- **Layer**: An individual visual node inside a Frame—either a structural element (container, heading, button, input) with inline styling and child Layers, or a text node.
- **Variant**: An alternative Canvas direction within the same Design Session (such as `A · Compact` vs `B · Sidebar`) allowing side-by-side comparison before implementation.
- **Revision**: An immutable snapshot of a Canvas at a point in time, recording whether the change was authored by an agent or a human reviewer, along with a summary.
- **Proposal**: A submitted design direction (optionally backed by a Canvas, preview link, or screenshot) presented for human review.
- **Review**: A structured human decision (`approved`, `rejected`, or `feedback`) attached to a Proposal or Canvas, readable programmatically by coding agents.
- **Design Question**: A structured question raised by an agent inside a Design Session with concrete options and optional free-text response, allowing decisions without manual chat copy-paste.
- **Connector**: A configured integration linking Slopstack Design to external repositories or services.
- **Unslop**: The design philosophy favoring minimal, flat, functional, high-density interfaces grounded in existing design systems while rejecting generic AI aesthetics (glow gradients, gratuitous nested cards, oversized hero headers, and decorative motion).
