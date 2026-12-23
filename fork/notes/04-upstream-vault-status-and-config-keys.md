# 04 - two upstream fixes: the `keys` of the config, Vault's status on a timeout

Upstream archived `minio/kes` on 2025-05-27. Its `master` has five commits after
`2025-03-12T09-35-18Z`, the release this fork starts from; none was released.
Two of them fix defects that this fork's `2025-03-12T09-35-18Z.aursu.1` has.

## The `keys` section created nothing

### Problem

`kesconf` reads `keys:` (a list of key names) into `File.Keys` and checks it for
duplicates, but nothing has created those keys since upstream's `0e49f95`
(#403, first in `2023-10-24T20-26-51Z`). A server with

```yaml
keys:
  - name: my-key
```

starts, and `kes key ls` is empty. The fork's KES documentation warns about
it (kes-docs note 09).

### Change

Upstream's `aacc4fd` ("add support for creating keys declaratively", fixes
upstream #519), cherry-picked unchanged:

- `kesconf` maps `keys:` to the new `Config.PredefinedKeys`;
- the server creates each of them when it starts and when its configuration
  is reloaded (`Server.Update`). A key that exists is left as it is
  (`kes.ErrKeyExists` is ignored); any other error stops the start or the
  reload;
- the choice of AES-256 or ChaCha20 moves to `crypto.DetermineSecretKeyType`,
  shared with `createKey`.

The comparison `err != kes.ErrKeyExists` is enough: every key store returns
the sentinel itself, and the cache in front of them (`keystore.go`) turns a
wrapped one into it.

A key store that cannot be reached at start now stops a server with `keys:`;
before, such a server started and failed on the first request. That was the
behaviour before upstream #403 as well.

## Vault: a timeout was not "unreachable"

### Problem

`internal/keystore/vault` `Status` reported a Vault that did not answer as
unreachable only when the error was `context.Canceled` **and**
`context.DeadlineExceeded`, which no error is. A timeout came back as a plain
error, so `/v1/ready` answered `502 key store is unavailable` instead of
`504 key store is not reachable`. The offline cache was not affected: it treats
every status error as offline.

### Change

Upstream's `8bfdb43` (#516), its `vault.go` line only: `&&` -> `||`. Its other
change, the Go version of upstream's CI, does not apply here (note 01).

## Why not the other upstream commits

- `2450744` (#520) adds a `version` field to the crypto requests and responses;
  the server neither reads nor sets it. MinIO's client, kms-go `kes` v0.3.1,
  does not send it (its `version` fields are the server version of `/version`
  and `/status`). Not taken (decision of 2026-12-22).
- `57b2dc0` (#521) and `63649d0` change only upstream's README.

## Tests

On the build host, `golang:1.27.5`:

- `TestPredefinedKeys` (`predefined_keys_test.go`): the keys exist after the
  start; `Update` with another list creates the new key; a second server on
  the same key store starts and does not replace the key (`CreatedAt`
  unchanged). It does not compile on `fork` before this change (no
  `PredefinedKeys`).
- `TestFileConfigKeys` (`kesconf/keys_test.go`): `keys:` becomes
  `PredefinedKeys`.
- `TestStatusTimeoutIsUnreachable` (`internal/keystore/vault/status_test.go`):
  a Vault that does not answer within the deadline gives an unreachable error.
  With the `&&` put back it fails: `got context deadline exceeded`.
- Live, the binary of `fork` and of this branch, each started twice with the
  config above plus a second key and an `fs` key store: before, `kes key ls`
  lists nothing; after, both keys after the first start, and the second start
  succeeds with the same keys.
- `go build`, `go vet`, `go test ./...`, `gofmt`, golangci-lint v2.15.0
  (0 issues).
