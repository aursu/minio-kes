# 05 - a policy rule with `*` before its end is refused

## Problem

A KES policy rule matches a request path exactly, or as a prefix when it ends
with `*` (kms-go `kes` v0.3.1, `policy.go`, `match`). Any other `*` is a
literal character. A rule written as a glob therefore matches nothing, and
the server accepted it without a word:

```yaml
policy:
  my-app:
    allow:
    - /v1/key/create/my-key*
    deny:
    - /v1/key/*/my-key-internal*   # denies nothing
```

On `2025-03-12T09-35-18Z.aursu.1` the identity of `my-app` created
`my-key-internal`: the deny rule failed open. The fork's KES documentation had
such rules in its examples until the docs audit (kes-docs notes 08 and 09).

## Change

`kesconf` `File.Config` checks every allow and deny rule
(`checkPolicyRule`): a `*` anywhere but at the end is refused with

```
kesconf: policy 'my-app': rule '/v1/key/*/my-key-internal*': '*' is allowed only as the last character, where it matches any path that starts with the rule
```

`File.Config` is where both a start and a reload (SIGHUP) of `kes server` turn
the file into the server's configuration, before the key store is connected:

- at start, the server does not start;
- on SIGHUP, it prints `Failed to reload server config: …` and keeps the
  configuration it runs.

A rule that ends with `*`, and `*` alone, are accepted as before.

## Why not the obvious alternatives

- **Implement globs** (`*` in the middle matching one path segment). The rule
  grammar is kms-go's `kes.Policy`, which the server uses to verify every
  request; a second grammar beside it would make the same rule mean two
  things. A refused rule is visible; a rule that silently changes meaning is
  not.
- **Warn and go on.** The warning goes to a log nobody reads at that moment,
  and the deny rule still denies nothing.
- **Check in `ymlToFile` (YAML parsing).** The periodic TLS reload reads the
  file with `ReadFile` too, and would log the policy error every interval.

## Tests

On the build host, `golang:1.27.5`:

- `TestPolicyRuleWildcard` (`kesconf/policy_rule_test.go`): trailing `*`,
  `*` alone and exact rules pass; `/v1/key/*/my-key-internal*`,
  `/v1/key/generate/*-app` and `/v1/key/**` are refused and named in the error.
  On `fork` it fails: those rules are accepted.
- Live, the binary of `fork` and of this branch with the policy above and an
  `fs` key store: before, the server starts and the `my-app` identity creates
  `my-key-internal`; after, the server does not start and prints the error
  above.
- `go build`, `go vet`, `go test ./...`, `gofmt`, golangci-lint v2.15.0
  (0 issues).
