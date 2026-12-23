# aursu/minio-kes

A maintained fork of [minio/kes](https://github.com/minio/kes), the key
encryption server that MinIO uses for server-side encryption (SSE-KMS,
SSE-S3). Upstream archived the repository on 2025-05-27; its last release is
`2025-03-12T09-35-18Z`. This fork builds KES for the servers and the Operator
of [aursu/minio](https://github.com/aursu/minio) and
[aursu/operator](https://github.com/aursu/operator):

- image `ghcr.io/aursu/kes:<tag>`, linux/amd64, the layout of the last
  official image (`/kes`, port 7373), for a Tenant's `spec.kes.image`;
- binaries `kes-linux-amd64` and `kes-linux-arm64` on each GitHub Release,
  with `.sha256sum` and a minisign signature;
- `kes update` takes the fork's releases and checks their signature.

## Branches and tags

- **`fork`**: the fork's code. It starts at upstream's last release,
  `2025-03-12T09-35-18Z` (commit `3516828`). Upstream's commits after that
  release were never released; two of them are taken, see note 04.
- **`master`**: upstream's `master` as archived, unchanged.
- **Release tags** `<upstream release>.aursu.<N>`, e.g.
  `2025-03-12T09-35-18Z.aursu.1`: the upstream release the code is built from,
  then the fork's release number. `kes --version` shows the tag.

## Releasing

A release is a pull request into `fork`, then an annotated tag on its merge
commit.

1. **Release pull request**: the text of the GitHub Release,
   `fork/releases/<tag>.md` ([releases/README.md](releases/README.md)). Without
   it the tag publishes nothing. Re-pin the `9-ubi-micro` digest in
   `Dockerfile.release` to the one the tag names now
   (`docker buildx imagetools inspect quay.io/rockylinux/rockylinux:9-ubi-micro`):
   Rocky rebuilds it on Sundays at about 08:30 UTC and the old digest stops
   resolving, so tag on the day of the re-pin.
2. **Tag** the merge commit: `git tag -a <tag>`.
3. **After the tag**, "Release image" builds and checks the image, publishes
   `:<tag>` and `:latest`, creates the GitHub Release, then "Release binaries"
   attaches the signed binaries. They need the repository secret
   `MINISIGN_SECRET_KEY`, the fork's release key (key ID `2E3AFDFB5DE980EF`,
   shared with aursu/minio and aursu/mc).

## Notes

| # | Change |
|---|--------|
| 01 | [CI baseline: Go 1.27.5, vulnerable modules updated, lint on golangci-lint v2](notes/01-ci-baseline.md) |
| 02 | [release build: image, binaries, version, smoke test](notes/02-release-build.md) |
| 03 | [`kes update` from the fork's releases](notes/03-update-from-fork-releases.md) |
| 04 | [two upstream fixes: the `keys` of the config, Vault's status on a timeout](notes/04-upstream-vault-status-and-config-keys.md) |
| 05 | [a policy rule with `*` before its end is refused](notes/05-policy-rule-wildcard.md) |
| 06 | [self describe for every identity; the cache default for `unused`](notes/06-self-describe-and-cache-default.md) |
| 07 | [the log streams `/v1/log/audit` and `/v1/log/error` deliver events](notes/07-log-streams.md) |
| 08 | [refused config sections, `--dev` on localhost, help texts, the sample config](notes/08-small-items-and-unsupported-sections.md) |
| 09 | [a log stream subscriber never blocks the server](notes/09-log-stream-subscribers.md) |
