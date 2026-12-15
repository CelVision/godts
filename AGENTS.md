# 常磐大逃杀 2D（GODTS / PHPDTS-2D）Agent Guidelines

## 1. Environment & Repository Architecture
- **Active 2D Codebase**:
  - `server/`: Authoritative 30Hz Go (`dts2d`, Go 1.23) real-time simulation engine (`server/internal/engine/`), WebSocket/HTTP lobby (`server/internal/lobby/`), SQLite persistence (`server/internal/store/`), protocol definitions (`server/internal/protocol/`), and normalized JSON configs (`server/data/`).
  - `client/`: Decoupled PixiJS v8 + Vue 3 + TypeScript + Vite + Tailwind v4 SPA (`client/src/`) and static runtime assets (`client/public/assets/`, `client/public/img/`).
  - `docs/`: Active 2D design specs and governance index ([`docs/README.md`](docs/README.md)); historical completed phase plans live under `docs/archive/`.
  - `scripts/`: Repository verification and tooling scripts (`scripts/verify.ps1`).
- **Legacy Reference Archive (`legacy/`)**:
  - `legacy/` holds the archived PHP + Yii3 + legacy SPA monorepo (`legacy/backend/`, `legacy/frontend/`, `legacy/contracts/`, `legacy/nginx/`, `legacy/Dockerfile`, `legacy/docker-compose.yml`, `legacy/docs/`, `legacy/deploy-ftp.yaml`), preserved strictly for gameplay parity inspection and historical comparison.
  - Never add runtime dependencies from `client/` or `server/` back into `legacy/`.
- **File Encoding & Line Endings**:
  - All source code, configs, JSON catalogs, and docs MUST be saved in **UTF-8 without BOM**. Avoid PowerShell `Set-Content` defaults; use .NET `[System.IO.File]::WriteAllText(..., (New-Object System.Text.UTF8Encoding($false)))` or agent editing tools.
  - Follow `.gitattributes` and `.editorconfig`: **LF** for `.go`, `.ts`, `.vue`, `.css`, `.json`, `.md`, `.sql`; **CRLF** for `.ps1`.

## 2. Asset & Data Boundaries
- **Authoritative Game Data**: Stored in `server/data/` (including split `server/data/items/*.json`, `server/data/maps/map_*.json`, `npcs.json`, `recipes.json`, `shops.json`, `special_craft.json`, `weapon_actions.json`, `clubs_base6.json`, `audio.json`). Manage item catalog edits through `server/cmd/catalog-ctl/` or direct JSON updates, never by overwriting from `legacy/`.
- **Static Media (`/img/` and `/assets/`)**: Active runtime avatars, location thumbnails, UI graphics, tile textures, props, and VFX reside under `client/public/img/` and `client/public/assets/`. `server/cmd/server/main.go` defaults `-img-dir` to `../client/public/img` and `-web-dir` to `../client/dist`.

## 3. Code Standards & Protocol Governance
All changes must adhere to [`docs/DEVELOPMENT_STANDARDS.md`](docs/DEVELOPMENT_STANDARDS.md):
- **Layered Dependencies**: `protocol`/`config` <- `engine`/`store` <- `lobby` <- `cmd/server` (`engine` MUST NOT import `lobby` or `store`).
- **Separate Runtime Judgment from Side Effects**: Keep pure rule predicates/math in stateless `judge_*.go` modules (no locks, no state mutation, no logs/news/DB side effects) with table-driven tests; keep state updates, VFX, and broadcasting in execution callers.
- **Single Protocol Source of Truth**: Define all WS and public HTTP DTOs in `server/internal/protocol/` and document changes in [`docs/dts2d_api_catalog.md`](docs/dts2d_api_catalog.md) alongside [`client/src/game/types.ts`](client/src/game/types.ts). Do NOT add new untyped `map[string]any` responses in `server/internal/lobby/`.
- **Client HTTP Boundary**: Never call raw `fetch(` inside Vue views or components; route all HTTP requests through `client/src/game/api.ts` or `client/src/game/configCache.ts`.
- **Hot-Path & File-Size Discipline**: Keep 30Hz `SimWorld` steps and PixiJS 60fps render loops free of full-world `w.actors` scans and per-tick large allocations. Keep new files <= 500 lines (hard cap 800 lines) and steadily decompose existing oversized monoliths on touch.

## 4. Repository Hygiene
- Keep temporary scripts and scratch dumps exclusively in `scratch/` (gitignored) and clean them up after tasks finish.
- Keep `server/bin/`, `server/*.db*`, `client/node_modules/`, and `client/dist/` gitignored.
- Do not add `legacy/` paths into active 2D workflows, builds, or client imports.

## 5. Verification & Test Suite
Run the unified repository verification gate before committing or deploying:
```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\verify.ps1
```
(Equivalent manual core checks: `gofmt -l .`, `go vet ./...`, `go test -count=1 ./...`, `go build -o bin/dts2d-server.exe ./cmd/server`, and `npm --prefix client run build`.)

If inspecting or maintaining `legacy/backend/` PHP code separately, PHP 7.4 (`C:\soft\7.4\php.exe`) / PHP 8.1 (`C:\soft\8.1\php.exe`) tests live under `legacy/backend/tests/`.
