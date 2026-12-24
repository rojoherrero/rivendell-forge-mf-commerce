# Engineering Guidelines — `rivendell-forge-mf-commerce`

Commerce Microfrontend Remote (`mf_commerce`, **Go + WebAssembly**) for **The Forge of Rivendell**, routed at `/mf/commerce/*` behind the `:8080` gateway per [ADR 0013](../rivendell-forge-docs/docs/adr/0013-microfrontends-architecture.md), [Spec 007](../rivendell-forge-docs/specs/007-microfrontends.md), and [Spec 008](../rivendell-forge-docs/specs/008-commissions-service.md).

## Architectural Rules

1. **Zero-React Imperative WASM Bridge:**
   - Expose the framework-agnostic `mount(container, bridge) => unmount` entrypoint defined in `../rivendell-forge-docs/contracts/mfe/forge-shell-v1.d.ts`.
   - Always use `bridge.authorizedFetch` for API calls and `bridge.getAuthState` / `bridge.onAuthChange` / `bridge.toast` / `bridge.navigate` — never read `sessionStorage` or implement token refresh loops inside the remote.
2. **Contract-Driven API & Shared Theme:**
   - Align DTOs with `../rivendell-forge-docs/openapi/commissions-v1.yaml` and reuse the Dark Elven Twilight Forge tokens from `../rivendell-forge-docs/contracts/mfe/twilight-forge-theme.css` without injecting global CSS resets/preflight.
3. **SOLID & Quality Gates:**
   - Keep pure Go domain/state logic cleanly separated from `syscall/js` DOM bindings so core logic runs fast under native `go test -race` without requiring a browser.
   - Keep every hand-written source and test file cohesive and ≤ 350 LOC, with ≥ 80% statement coverage and a minimal non-root `static-web-server` OCI container build.
