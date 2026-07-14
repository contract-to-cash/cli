# c2c — Contract-to-Cash Scaffolder

[![CI](https://github.com/contract-to-cash/cli/actions/workflows/ci.yml/badge.svg)](https://github.com/contract-to-cash/cli/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

`c2c` is the command-line entry point to the [contract-to-cash/core](https://github.com/contract-to-cash/core) ecosystem. It scaffolds a runnable service project — HTTP handlers, configuration, in-memory infrastructure, Makefile, and Dockerfile — wired to the core billing framework, and generates plugin, payment-gateway, and repository skeletons for it.

Generated projects follow core's "bring your own DB / bring your own gateway" model: the scaffolds compile out of the box against in-memory implementations, and you swap in your own persistence and payment adapters afterward.

## Features

- **Project scaffolding** — `c2c init` generates a complete, buildable service (cobra CLI, HTTP server, config, in-memory infrastructure).
- **Interactive or non-interactive** — A guided wizard (contract types, billing cycles, pricing models, plugins, Docker), or fully flag-driven with `--no-interactive`.
- **Plugin skeletons** — Generate a plugin stub for any of core's 23 hook interfaces with `c2c add plugin`.
- **Gateway & repository stubs** — Scaffold a `port.PaymentGateway` adapter or an in-memory repository with `c2c add gateway` / `c2c add repository`.
- **Local core development** — Point generated projects at a local core checkout via `--core-path` or `C2C_CORE_PATH` (emits a `replace` directive).
- **Version-pinned templates** — Templates are tested against a known-compatible core release (`CompatibleCoreVersion`).

## Installation

Requires **Go 1.25** or later.

```bash
go install github.com/contract-to-cash/cli@latest
```

`go install` names the binary after the module's last path segment, so this installs a binary called **`cli`** into `$(go env GOPATH)/bin`. The tool refers to itself as `c2c` (its command name), so rename or symlink it:

```bash
mv "$(go env GOPATH)/bin/cli" "$(go env GOPATH)/bin/c2c"
```

### From source

```bash
git clone https://github.com/contract-to-cash/cli.git
cd cli
make build      # produces ./c2c
# or: make install   # go install . (installs a binary named 'cli')
```

## Quick Start

Generate a service, then build it:

```bash
c2c init demo --no-interactive
cd demo
go mod tidy
make run
```

The generated service starts an HTTP server on port 8080 (`GET /health`, contract/invoice/payment endpoints). See the generated `README.md` for the full endpoint list.

### Developing against a local core checkout

If you have a local clone of `contract-to-cash/core`, point the generated project at it so it resolves core through a `go.mod` `replace` directive instead of the published module:

```bash
c2c init demo --no-interactive --core-path /path/to/core
# equivalently:
C2C_CORE_PATH=/path/to/core c2c init demo --no-interactive
```

## Commands

| Command | Description |
|---|---|
| `c2c init <service-name>` | Scaffold a new service project built on core. |
| `c2c add plugin <plugin-name>` | Generate a plugin skeleton implementing selected hooks. |
| `c2c add gateway <gateway-name>` | Generate a `port.PaymentGateway` adapter stub. |
| `c2c add repository <entity-name>` | Generate an in-memory repository for an entity. |

`<service-name>`, `<plugin-name>`, `<gateway-name>`, and `<entity-name>` must be lowercase alphanumeric with hyphens (e.g. `my-service`), not starting or ending with a hyphen.

The `add` commands operate on the current directory, so run them from inside a generated project.

### `c2c init`

Scaffolds a service project. Without `--no-interactive` it launches a wizard covering the Go module path, port, local core path, currency, contract types, billing cycles, pricing models, plugins to include, and whether to emit a Dockerfile. With `--no-interactive` it uses sensible defaults (subscription / monthly / flat, Docker on).

| Flag | Default | Description |
|---|---|---|
| `-m`, `--module` | `github.com/<service-name>` | Go module path for the generated project. |
| `--core-version` | `latest` | Core version to require. `latest` is not a valid module version, so it falls back to the templates' pinned `CompatibleCoreVersion`. |
| `--core-path` | _(unset)_ | Path to a local core checkout; writes a `replace` directive into the generated `go.mod`. Falls back to the `C2C_CORE_PATH` env var. |
| `--currency` | `JPY` | Currency for generated plugin code (`JPY`, `USD`, `EUR`). Only used when plugins are generated. |
| `--port` | `8080` | Default HTTP server port (1–65535). |
| `--no-interactive` | `false` | Skip the wizard and scaffold with defaults. |

```bash
c2c init billing-svc --no-interactive --module github.com/acme/billing --port 9090
```

### `c2c add plugin`

Generates a plugin skeleton under `internal/plugin/` implementing the hooks you select. Without `--hooks` it launches an interactive hook selector; with `--hooks` it is non-interactive.

| Flag | Default | Description |
|---|---|---|
| `--hooks` | _(unset)_ | Comma-separated hook names to implement (see the hook table below). |
| `--currency` | `JPY` | Currency for generated hook stubs (`JPY`, `USD`, `EUR`). |

```bash
c2c add plugin loyalty --hooks discount,contract-activate
```

Available hook names (core exposes 23 hook interfaces, each ISP-segregated — implement only what you need):

| Category | Hook names |
|---|---|
| Billing calculation | `discount`, `tax`, `invoice-lifecycle` |
| Contract lifecycle | `contract-create`, `contract-activate`, `contract-suspend`, `contract-resume`, `contract-cancel`, `contract-cancel-scheduled`, `contract-cancel-unscheduled`, `contract-renew`, `contract-trial-end` |
| Payment | `before-charge`, `after-charge`, `payment-failed`, `refund`, `compensation-executed` |
| Metrics | `contract-change`, `invoice-issued`, `payment-processed` |
| Invoice generation | `invoice-generation` |
| Credit note | `credit-note-issued`, `invoice-revised` |

### `c2c add gateway`

Generates a payment gateway adapter under `internal/infrastructure/` that implements core's `port.PaymentGateway`. Without `--methods` (and without `--no-interactive`) it launches an interactive method selector.

| Flag | Default | Description |
|---|---|---|
| `--methods` | _(unset)_ | Comma-separated payment methods. Values must match core's `port.PaymentMethodType` constants: `credit_card`, `debit_card`, `bank_transfer`, `convenience_store`, `qr_code`, `carrier`. |
| `--no-interactive` | `false` | Skip prompts; defaults to `credit_card`. |

```bash
c2c add gateway stripe --methods credit_card,bank_transfer
```

### `c2c add repository`

Generates an in-memory repository (and test) for an entity under `internal/infrastructure/`. It has no flags.

```bash
c2c add repository subscription
```

## Environment Variables

| Variable | Used by | Description |
|---|---|---|
| `C2C_CORE_PATH` | `c2c init` | Fallback for `--core-path`. When set (and `--core-path` is not passed), the generated `go.mod` resolves core from this local checkout via a `replace` directive. |

## Generated Project Structure

`c2c init` produces a buildable service. A default (`--no-interactive`) project looks like:

```
demo/
├── cmd/
│   ├── root.go              # cobra root command
│   └── serve.go             # HTTP server command
├── internal/
│   ├── config/              # Configuration (env-driven)
│   ├── handler/             # HTTP handlers
│   └── infrastructure/      # In-memory repositories & gateways (swap for your own)
├── main.go
├── go.mod                   # requires contract-to-cash/core; optional replace directive
├── Makefile                 # tidy / build / run / test / vet
├── Dockerfile               # emitted unless disabled in the wizard
├── .gitignore
└── README.md
```

`c2c add plugin` adds files under `internal/plugin/`; `add gateway` and `add repository` add files under `internal/infrastructure/`.

### Next steps in a generated project

```bash
go mod tidy
make test        # run tests
make build       # build the service binary
make run         # build and start the HTTP server
```

Then replace the in-memory implementations in `internal/infrastructure/` with your own database-backed repositories and real payment gateway adapters.

## Core Compatibility

The scaffold templates target a specific `contract-to-cash/core` release, recorded as `CompatibleCoreVersion` (currently **`v0.1.0`**) in `internal/scaffold`. This is the version generated projects are pinned to and tested against:

- `c2c init` prints the compatible core version on completion.
- When `--core-version` is empty or `latest` (a value `go` cannot use in `go.mod`), generated projects pin to `CompatibleCoreVersion`.
- `CompatibleCoreVersion` is bumped whenever the templates are updated to match a new core API.

## Development

```bash
make build   # build ./c2c
make test    # go test ./...
make vet     # go vet ./...
```

CI additionally type-checks the generated output against a `contract-to-cash/core` checkout.

## License

[MIT](LICENSE)
