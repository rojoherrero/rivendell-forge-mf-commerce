# Changelog — `rivendell-forge-mf-commerce`

Chronological record of completed slices, refactors, verification results, and metrics for the Commerce MFE Remote (Go + WebAssembly).

---

## 2026-12-25 — Slice 8.2: Go + WebAssembly Staff Commissions MFE

### Summary of Changes
- **Pure-Go Domain, API Client & UI (`internal/domain/`, `internal/api/`, `internal/ui/`):**
  - Implemented OpenAPI-aligned DTOs, role-gated workflow permissions (`steward`, `master_smith`, `smith`, `patron`), deactivated-smith start guard, form validation, and Twilight Forge status/priority/reservation formatters.
  - Implemented `api.Client` over a `Transport` port (DIP) covering all `openapi/commissions-v1.yaml` endpoints + `GET /v1/materials` with structured `{code, message, request_id}` error parsing.
  - Implemented XSS-safe `html/template` rendering (`render_page.go`, `render_card.go`, `render_drawer.go`, `render_modals.go`), pure state controller (`controller.go`, `state.go`, `events.go`), Submit & Approve modals (including live gRPC `check-materials` availability preview), Detail Drawer with lifecycle timeline & role-gated actions, and Host TanStack Query cache invalidation (`["materials"]`, `["material-reservations"]`).
- **WASM Adapter, Entry & Scoped Styles (`cmd/commerce/`, `internal/wasm/`, `web/`):**
  - Implemented thin `//go:build js && wasm` `ForgeShellBridge` adapter (`authorizedFetch`, `getAuth`, `subscribeAuth`, `pushToast`, `invalidateQueries`, `navigate`) and delegated DOM lifecycle (`Mount` / `unmount` with full `js.Func` cleanup and focus-preserving search filtering).
  - Added native ESM `web/entry.js`, scoped Dark Elven Twilight Forge stylesheets (`web/styles/{base,overlays}.css`, zero global preflight), `scripts/build.sh` content-hashing pipeline, `sws.toml`, and multi-stage `Containerfile` (`golang:1.27-alpine` → rootless `joseluisq/static-web-server:3.0.0-beta.6`).

### Metrics & Verification
- **Tests & Coverage (`make coverage`):** **97.3%** statement coverage across `./internal/...` under `go test -race`; `go vet ./...` and `GOOS=js GOARCH=wasm go vet ./...` clean; max file **305 LOC**.
- **Container & Live E2E:** Built **17.2 MB** rootless SWS v3 OCI image (`rivendell-forge-mf-commerce:local`); verified `no-cache` on `/mf/commerce/entry.js`, `immutable` + `application/wasm` (`0061736d` magic bytes) on `/mf/commerce/assets/commerce-*.wasm`, live Node 22 WASM mount/API render/unmount against `http://localhost:8080`, and stop/restart failure isolation.
