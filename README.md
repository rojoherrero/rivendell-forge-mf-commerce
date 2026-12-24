# `rivendell-forge-mf-commerce` — Commerce Microfrontend Remote (Go + WebAssembly)

![Go + WebAssembly](https://img.shields.io/badge/Go-WebAssembly-654FF0?logo=webassembly&logoColor=white) ![Coverage](https://img.shields.io/badge/coverage-planned-lightgrey) ![Runtime](https://img.shields.io/badge/runtime-MFE%20Remote%20%C2%B7%20WASM%20Bridge-6E56CF) ![License](https://img.shields.io/badge/license-MIT-blue)

> **Status:** Planned *(Slice 8.2 — repository bootstrapped; implementation not yet started)*

Independently deployable **Go + WebAssembly** microfrontend remote (`mf_commerce`) serving the **Commissions** workflow (Slice 8.2) and future **Treasury / Billing** views (Slice 10) inside the Rivendell Forge Staff Console (`rivendell-forge-web`).

## Architecture & Contracts

- **MFE Architecture:** [ADR 0013](https://github.com/rojoherrero/rivendell-forge-docs/blob/main/docs/adr/0013-microfrontends-architecture.md) & [Spec 007](https://github.com/rojoherrero/rivendell-forge-docs/blob/main/specs/007-microfrontends.md)
- **Domain Spec & API:** [Spec 008](https://github.com/rojoherrero/rivendell-forge-docs/blob/main/specs/008-commissions-service.md) & [openapi/commissions-v1.yaml](https://github.com/rojoherrero/rivendell-forge-docs/blob/main/openapi/commissions-v1.yaml)
- **Host Bridge Contract:** Mounts imperatively into `rivendell-forge-web`'s `<ImperativeRemoteMount>` via `mount(container, bridge) => unmount` using `ForgeShellBridge` ([contracts/mfe/forge-shell-v1.d.ts](https://github.com/rojoherrero/rivendell-forge-docs/blob/main/contracts/mfe/forge-shell-v1.d.ts))
- **Runtime:** Served at `/mf/commerce/*` behind the `:8080` Caddy Edge Gateway on rootless Rust `static-web-server` (`sws.toml` with `.wasm` MIME & immutable caching)
