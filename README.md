# `rivendell-forge-mf-commerce` — Commerce Microfrontend Remote (Go + WebAssembly)

![Go + WebAssembly](https://img.shields.io/badge/Go-WebAssembly-654FF0?logo=webassembly&logoColor=white) ![Coverage](https://img.shields.io/badge/coverage-97.3%25-brightgreen) ![Runtime](https://img.shields.io/badge/runtime-MFE%20Remote%20%C2%B7%20WASM%20Bridge-6E56CF) ![License](https://img.shields.io/badge/license-MIT-blue)

Independently deployable **Go 1.27 + WebAssembly** microfrontend remote (`mf_commerce`) serving the **Commissions** workflow (Slice 8.2) and future **Treasury / Billing** views (Slice 12) inside the Rivendell Forge Staff Console (`rivendell-forge-web`).

## Architecture & Contracts

- **MFE Architecture:** [ADR 0013](https://github.com/rojoherrero/rivendell-forge-docs/blob/main/docs/adr/0013-microfrontends-architecture.md) & [Spec 007](https://github.com/rojoherrero/rivendell-forge-docs/blob/main/specs/007-microfrontends.md)
- **Domain Spec & API:** [Spec 008](https://github.com/rojoherrero/rivendell-forge-docs/blob/main/specs/008-commissions-service.md) & [openapi/commissions-v1.yaml](https://github.com/rojoherrero/rivendell-forge-docs/blob/main/openapi/commissions-v1.yaml)
- **Host Bridge Contract:** Mounts imperatively into `rivendell-forge-web`'s `<ImperativeRemoteMount>` via `mount(container, bridge) => unmount` using `ForgeShellBridge` ([contracts/mfe/forge-shell-v1.d.ts](https://github.com/rojoherrero/rivendell-forge-docs/blob/main/contracts/mfe/forge-shell-v1.d.ts)) — zero React, zero npm dependencies, sharing the Host's single-flight `401` refresh lock, toasts, and TanStack Query cache invalidation.
- **Runtime:** Served at `/mf/commerce/*` behind the `:8080` edge gateway on rootless Rust `joseluisq/static-web-server:3.0.0-beta.6` (`sws.toml` with `no-cache` on `/entry.js`, `immutable` + `Content-Type: application/wasm` on content-hashed `/assets/*.wasm`, `/assets/*.css`, and `/assets/wasm_exec-*.js`).

## Common Commands

```bash
make gen-contracts   # Sync forge-shell-v1.d.ts & twilight-forge-theme.css from rivendell-forge-docs
make vet             # Run go vet for native linux/amd64 and GOOS=js GOARCH=wasm
make test            # Run pure-Go domain, API client, and UI tests with -race
make coverage        # Generate coverage/coverage.out + coverage/index.html & update badge
make build           # Compile dist/entry.js + hashed dist/assets/* WASM bundle
make build-image     # Build minimal rootless static-web-server OCI image
```
