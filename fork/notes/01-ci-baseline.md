# 01 - CI baseline: Go 1.27.5, vulnerable modules updated, lint on golangci-lint v2

## Problem

Upstream's last release, `2025-03-12T09-35-18Z`, was built with Go 1.24.1.
Built with Go 1.27.5 and scanned with govulncheck v1.11.0, its code reaches 13
known vulnerabilities in four modules:

| Module | In the release | Fixed in |
|---|---|---|
| `golang.org/x/net` | 0.34.0 | 0.64.0 |
| `google.golang.org/grpc` | 1.70.0 | 1.83.1 |
| `golang.org/x/text` | 0.22.0 | 0.39.0 |
| `github.com/go-jose/go-jose/v4` | 4.0.5 | 4.1.4 |

The image `quay.io/minio/kes:2025-03-12T09-35-18Z` also carries the
vulnerabilities of the Go 1.24.1 standard library.

The CI would not run either:
- the workflows used Go 1.24 and golangci-lint v1.64.5, which refuses a
  module that needs a newer Go;
- `release.yml` ran goreleaser, which publishes to `minio/kes`;
- `issues.yaml` added issues to a MinIO project with a token the fork does
  not have.

## Change

- **Modules.** `x/net` 0.64.0, `grpc` 1.83.1, `go-jose` 4.1.4; `x/text` 0.44.0
  comes with `x/net`. grpc 1.83 brought `go.opentelemetry.io/otel/trace` 1.44.0,
  itself vulnerable (GO-2026-6974), so otel goes to 1.47.0. grpc 1.83 needs
  `go 1.26.0` in `go.mod`; the `toolchain go1.24.1` line goes. govulncheck now
  finds none.
- **`internal/keystore/fortanix`**: an error printed the HTTP status code with
  `%q`, which renders an int as a quoted character. `go vet` with Go 1.27
  reports it and `go test` stops the package; now `%d`.
- **`.golangci.yml`** in golangci-lint v2 format (`golangci-lint migrate`), the
  same linters. v2 runs stylecheck (ST) and quickfix (QF) under `staticcheck`,
  which v1 did not run here, so they are left out; `prealloc` is left out for
  tests (one literal in `api_test.go`). 0 issues.
- **`.github/workflows/go.yml`** on Go 1.27.5:
  - jobs: build and vet, lint (golangci-lint v2.15.0, as aursu/minio and
    aursu/mc), test on Linux, Windows and macOS, govulncheck v1.11.0;
  - actions pinned by commit;
  - runs on pull requests into `fork` and on pushes to it.
- **Removed:** `release.yml`, `.goreleaser.yml`, `issues.yaml`. The release
  build is `Dockerfile.release` (note 02).

## Why not the obvious alternatives

- **Start from upstream's `master`.** It has four commits after the last
  release (a condition fix, a `version` field in crypto requests, declarative
  keys, a README edit) and the deprecation notice. Upstream never released them,
  and every user runs `2025-03-12T09-35-18Z`. The fork's first release is that
  code with what makes it safe to run.
- **Update every module.** Only the vulnerable ones and what they pull in:
  each update is a change to a key server's behaviour that nobody tested
  upstream.
- **Keep golangci-lint v1.** It cannot lint a module that needs Go 1.26.

## Tests

On the build host, Go 1.27.5:
- `go build`, `go vet` and `go test ./...` pass;
- govulncheck v1.11.0: no vulnerabilities;
- golangci-lint v2.15.0: `config verify` passes, 0 issues.
