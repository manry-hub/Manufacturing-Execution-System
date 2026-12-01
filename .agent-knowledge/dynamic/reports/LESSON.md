# Lessons

- When writing or drafting project documentation (PRD, SDD, technical specifications, ADR), always use English as the canonical language for system documentation, unless the user explicitly requests another language.

- Always adhere strictly to `DESIGN.md` light theme specifications (`surface: #FFFFFF` page canvas). Dark canvas backgrounds (`bg-slate-950`) are prohibited. Use Atlassian semantic lozenges with visible 1px borders, apply sentence case for all UI copy (buttons, table headers, labels, lozenges), and never replace canonical Atlassian design tokens with arbitrary, non-tokenized neon gradient palettes.

- It is strictly forbidden to fabricate or hardcode mock/dummy data in the frontend solely to match a visual reference without actual data integration. If the system lacks the necessary endpoints or data structures, transparently explain these limitations to the user. Either build backend endpoints that derive real data from the database/telemetry, or propose alternative visualizations that are fully compatible with the existing system data.

- Upon completing a feature or task, do not automatically execute `git commit` or `git push` operations without the user's approval. Always perform local verification first (linting, testing, building), provide a summary of the completed changes, and obtain explicit permission from the user before proceeding with `git commit` and `git push`.

- For this MES RBAC design, treat an explicitly requested "System Administrator" as a documented, global, full-access role covering all catalog permissions—including integration operations. Even for this role, maintain auditing, session controls, and validation mechanisms.

- For this MES target architecture, distinguish between system ownership and integration access: the MES is operated exclusively by the Production department. The Quality, Maintenance, Warehouse, and PPIC departments own and operate within the QMS, MMS, WMS, and PPSS systems, respectively. The MES exchanges integration data with these systems rather than assigning their departmental users roles within the MES itself. - It is strictly prohibited to open, read, or display confidential files or environment-related files (e.g., `.env`, private keys, passwords, access tokens), in accordance with the strict guidelines set out in `SAFE-OPERATIONS.md`. Use documented schema declarations or environment variables, and never output the contents of sensitive files.

- When a user provides a response to a clarification request or selects an architectural option (e.g., "option b"), formulate and present a concise, actionable plan before proceeding with any large-scale execution on the codebase or database.

- Always adhere to the established codestyle guidelines (found in `.agent-knowledge/static/rules/codestyle/TYPESCRIPT-NESTJS.md` and `REACT.md`) and ensure consistent use of the English language across all canonical project documents (such as `PRD.md`, `ARCHITECTURE.md`, and `DATABASE.md`).

- In ISO 22400-2 & SEMI E10 OEE calculations, always dissociate calendar time (24h) from Planned Production Time (PPT). Non-scheduled time (off-shift periods, weekends, and factory shutdowns without scheduled orders) must be explicitly categorized as Non-Scheduled Time and excluded from PPT, preventing catastrophic degradation of Availability and false reporting of massive undefined hours.

- In multi-cavity injection molding Performance calculations, theoretical operating time must be computed as total shots multiplied by ideal cycle time per shot (or total parts multiplied by cycle time per cavity unit), never multiplying total parts directly by the full shot cycle time which multiplies cavity count twice.

- In Microsoft SQL Server with Prisma, a standard `@unique` constraint enforces uniqueness on `NULL` (allowing only a single `NULL` row). For nullable external reference keys such as `erpWorkOrderRef` where multiple nulls can exist for manual or non-ERP orders, use `@@index` instead of `@unique` in Prisma schema and enforce uniqueness programmatically within service transactions.

- Ketika menyelesaikan suatu tugas, implementasi fitur, atau penyesuaian substansial, segera catat dan mutakhirkan laporan tugas bernomor di `.agent-knowledge/dynamic/reports/tasks/` sesuai template `TASKS-TEMPLATE.md` sebagai bagian integral dari definisi penyelesaian pekerjaan (definition of done), sebelum meminta konfirmasi langkah berikutnya atau meminta persetujuan git kepada pengguna, tanpa pernah menunggu pengguna mengingatkan atau memintanya secara manual.

- When executing Orca orchestration or CLI commands (`orca`, `orca-ide`, or `$ORCA_CLI_COMMAND`), run with host permissions (unsandboxed / `BypassSandbox: true`) because Orca Desktop's runtime metadata, IPC UNIX sockets, and database reside in `~/.config/orca` outside the workspace directory.

- When starting feature implementation or committing changes in this repository, verify the current branch first and create a `feature/<slug>` branch from `develop` (or `hotfix/<slug>` from `main`) before making edits or commits, never developing or committing directly on permanent branches (`main`, `develop`).

- When completing a task, implementing a feature, or making a substantial adjustment, promptly document and update the numbered task report located in `.agent-knowledge/dynamic/reports/tasks/`—following the [`TASKS-TEMPLATE.md`](http://TASKS-TEMPLATE.md) template—as an integral part of the definition of done.
