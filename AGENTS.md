# Engineering Guidelines — `rivendell-forge-mf-commerce`

> **Status: Go + WASM CRUD Frozen (Maintenance-Only)** — Per [`../rivendell-forge-docs/docs/adr/0016-standardize-mfes-on-react-retire-wasm-crud.md`](../rivendell-forge-docs/docs/adr/0016-standardize-mfes-on-react-retire-wasm-crud.md), WebAssembly is retired for CRUD UIs across The Forge of Rivendell and this remote is scheduled for a dedicated in-place rewrite to **React 19 / TypeScript (`@module-federation/vite`)** in **Slice 14** (ahead of Slice 16 Treasury / Billing). Limit Go+WASM changes here to critical bug or contract fixes; skip non-essential refactors.

Commerce Microfrontend Remote (`mf_commerce`, **Go + WebAssembly**) for **The Forge of Rivendell**, routed at `/mf/commerce/*` behind the `:8080` gateway per [ADR 0013](../rivendell-forge-docs/docs/adr/0013-microfrontends-architecture.md), [Spec 007](../rivendell-forge-docs/specs/007-microfrontends.md), and [Spec 008](../rivendell-forge-docs/specs/008-commissions-service.md).

## Architectural Rules

1. **Zero-React Imperative WASM Bridge:**
   - Expose the framework-agnostic `mount(container, bridge) => unmount` entrypoint defined in `../rivendell-forge-docs/contracts/mfe/forge-shell-v1.d.ts`.
   - Always use `bridge.authorizedFetch` for API calls and `bridge.getAuth` / `bridge.subscribeAuth` / `bridge.pushToast` / `bridge.navigate` / `bridge.invalidateQueries` — never read `sessionStorage` or implement token refresh loops inside the remote.
2. **Contract-Driven API & Shared Theme:**
   - Align DTOs with `../rivendell-forge-docs/openapi/commissions-v1.yaml` (and `materials-v1.yaml` for material selection) and reuse the Dark Elven Twilight Forge CSS custom properties from `../rivendell-forge-docs/contracts/mfe/twilight-forge-theme.css` strictly scoped under `.mf-commerce` without injecting global CSS resets/preflight.
3. **SOLID & Quality Gates:**
   - Keep pure Go domain, API client, and HTML template rendering logic cleanly separated from `syscall/js` DOM bindings (`internal/wasm/` & `cmd/commerce/`) so core logic runs fast under native `go test -race` without requiring a browser.
   - Keep every hand-written source and test file cohesive and ≤ 350 LOC, with ≥ 80% statement coverage and a minimal non-root `static-web-server` OCI container build.
