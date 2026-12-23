# 06 - self describe for every identity; the cache default for `unused`

## Self describe answered 404 to every identity but the admin

### Problem

`GET /v1/identity/self/describe` (`kes identity info` without an argument) is
open to any client with a certificate; the server identifies the caller from
it (`insecureIdentifyOnly`). For an identity other than the admin,
`selfDescribeIdentity` looked the policy up by `req.Resource`, which is empty
for this path, instead of by `req.Identity`. Every such identity got
`404 identity does not exist`; on aursu.1, `kes identity info` with an
identity of a policy printed `Error: identity does not exist`.

With the lookup fixed, a second defect showed: since upstream #403 the server
sent the policy as a nested object (`"policy": {"name": …, "allow": …}`), while
kms-go `kes` v0.3.1 `Client.DescribeSelf` decodes the name as a string and the
rules at the top level. Every client failed with `json: cannot unmarshal
object into Go struct field Response.policy of type string`. MinIO does not
call this API; `kes identity info` does.

`kes identity info` then printed each rule as `{}`: it ranged over the values
of the rule maps instead of their keys. It also printed a creation time of the
policy that the API never sends (`0001-01-01 00:00:00`).

### Change

- `server.go` `selfDescribeIdentity`: look the identity up by `req.Identity`.
- `internal/api` `SelfDescribeIdentityResponse`: `policy` (the name), `allow`
  and `deny` at the top level, the shape the kms-go client decodes. The admin's
  answer does not change.
- `cmd/kes/identity.go`: print the rules sorted by name; no policy creation
  time.

## The cache default for `unused` set `any`

### Problem

`configureCache` (`cmd/kes/server.go`), when the config has no
`cache.expiry.unused`:

```go
if c.ExpiryUnused == 0 {
	c.Expiry = 30 * time.Second
}
```

It set `any`, overriding whatever `cache.expiry.any` said, and left `unused` at
zero, which turns the unused eviction off. A config with `any: 5m` and no
`unused` cached every key for 30 seconds. Upstream issue #460; the fork's KES
documentation tells readers to always set `unused` (kes-docs note 09).

### Change

The default goes to `ExpiryUnused`. Defaults: `any` 5 minutes, `unused` 30
seconds, each only when not set.

## Tests

On the build host, `golang:1.27.5`:

- `TestSelfDescribeNonAdmin` (`self_describe_test.go`): an identity with a
  policy describes itself through the kms-go client and gets its identity, the
  policy name and its allow rule. On `fork` it fails.
- `TestConfigureCache` (`cmd/kes/cache_test.go`): five cases, set and unset.
  On `fork` three fail (`got any 30s unused 0s`).
- Live, the binary of `fork` and of this branch, `kes identity info` with the
  identity of a policy: before, `Error: identity does not exist`; after, the
  identity, `Role User`, the policy and its rule.
- `go build`, `go vet`, `go test ./...`, `gofmt`, golangci-lint v2.15.0
  (0 issues).
