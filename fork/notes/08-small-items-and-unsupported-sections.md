# 08 - refused config sections, `--dev` on localhost, help texts, the sample config

Step 5 of the aursu.2 plan: the small findings of the docs audit (kes-docs
notes 07–09) and three decisions of 2026-12-22.

## `tls.proxy` is refused (decision a)

`kesconf` reads `tls.proxy.identities` and `tls.proxy.header.cert` into
`File.TLS.Proxies` and `ForwardCertHeader`, but nothing has used them since
upstream `2023-11-09T17-35-47Z` (#414). Behind a proxy every request was
refused (`403 identity not found`); the docs audit saw it live with nginx.

`File.Config` now refuses a config that lists proxy identities:

```
kesconf: tls.proxy is not supported: connect clients to the KES server directly and remove tls.proxy.identities
```

A forwarding header without identities does nothing and stays accepted:
upstream's sample config set it with an empty identity list, and configs
copied from it must keep loading.

**Why not wire `internal/https` `TLSProxy` back in.** It trusts the identity a
proxy forwards in a header, which is a security-sensitive feature that nobody
here uses; a refused config is visible, a half-working proxy path is not.

## `keystore.kes` is refused (decision c)

The YAML schema has a `kes` key store (endpoint, enclave, TLS), and
`ymlToKeyStore` never mapped it: such a config failed with `kesconf: no
keystore specified`. It now fails with

```
kesconf: keystore 'kes' is not supported: a KES server cannot use another KES server as its key store
```

## `--dev` listens on 127.0.0.1 (decision b)

`kes server --dev` listened on `0.0.0.0:7373` (all interfaces), while its help
said `127.0.0.1:7373`. Development mode has an in-memory key store and prints
its admin API key; it should not be reachable from other hosts. The default
is now `127.0.0.1:7373`; `--addr` still sets any address. A server with a
config file keeps `0.0.0.0:7373` as its default.

## Help and banner texts

- `kes key ls --help`: the example `kes key ls 'my-key*'` listed nothing; a key
  listing takes a prefix (`*` alone lists everything). The example is now
  `kes key ls my-key`. `kes policy ls` and `kes identity ls` strip a trailing
  `*` on the server, so their examples stay.
- `kes server --help` and the start banner (with a config and `--dev`) named
  upstream's quick start and `min.io/docs/kes`; they name the fork's site,
  `https://aursu.github.io/minio/kes/`.
- Typos: "confg" (`kes server --help`), "Scrap rate" (`kes metric --help`).

## `server-config.yaml`

The annotated sample is the source of the KES site's sample config page. The
docs audit corrected it there (kes-docs note 09: TLS flags, `skip_auth`, the
rule grammar, the policy examples, the `unused` default, log defaults,
`keys`, key store defaults, `gemalto` `retry`). The file is now that text,
with the `tls.proxy` section replaced by a comment that it is refused. The
sample is a reference that lists every key store; it is not meant to load
as it is.

**Brought to aursu.2 (2026-12-23).** The text was written against
`aursu.1` before #2, #4 and #5 were merged, and the independent review of
the release found it out of date. Its comments now say what aursu.2 does:
`keys:` creates the keys at start and on reload (with a note for several
servers on one key store), `unused` defaults to 30 seconds, a rule with
`*` before its end is refused, the log streams deliver events at the
levels of `log.error` and `log.audit`, and an audit event is written per
key created, imported or deleted, not per request.

## Tests

On the build host, `golang:1.27.5`:

- `TestTLSProxyRefused` and `TestKESKeyStoreRefused`
  (`kesconf/unsupported_test.go`, `testdata/kes-keystore.yml`). On `fork` both
  fail: the first gets to the TLS files, the second ends with `no keystore
  specified`.
- Live, `kes server --dev` of `fork` and of this branch, the listening socket
  from `/proc/<pid>/net/tcp6` and `tcp`: before `[::]:7373`, the banner also
  listing the container's address; after `127.0.0.1:7373` only, the banner
  naming the fork's site.
- `kes server --help`, `kes metric --help`, `kes key ls --help` of this
  branch show the texts above.
- `go build`, `go vet`, `go test ./...`, `gofmt`, golangci-lint v2.15.0
  (0 issues).
