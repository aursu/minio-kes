# 03 - `kes update` from the fork's releases

## Problem

`kes update` took the latest release of `minio/kes` from the GitHub API and
checked its download with MinIO's minisign key. On a binary of this fork it
would have replaced the fork's build with upstream's `2025-03-12T09-35-18Z`,
the build note 01 replaces.

It did not work upstream either. The release tag was parsed into a
`time.Time`, and the download URL was built with `fmt.Sprintf("v%v", version)`,
i.e. `.../download/v2025-03-12 09:35:18 +0000 UTC/kes-linux-amd64`. That is no
asset, so the signature download failed.

## Change

`cmd/kes/update.go`:
- **Releases** are those of `aursu/minio-kes`: the API's `releases/latest`, and
  the binary `https://github.com/aursu/minio-kes/releases/download/<tag>/kes-<os>-<arch>`
  with `.minisig` next to it.
- **Tags**: only `<YYYY-MM-DDTHH-MM-SSZ>.aursu.<N>` passes (`parseReleaseTag`),
  because the tag goes into the URL. Releases are ordered by the upstream time,
  then by N. A version given on the command line takes the same form.
- **Signature**: the default key is the fork's release key
  (`RWTvgOld+/06Lrk1N2l2Xl/dlFuXqfNFB94zvnrREww9vLNQix3OIt16`, key ID
  `2E3AFDFB5DE980EF`, shared with aursu/minio and aursu/mc). `--minisign-key`
  still replaces it.
- **Help**: the examples name the fork's tags and linux binaries; the
  releases have linux-amd64 and linux-arm64 only.

A binary without `ReleaseTag` (a development build) has no release version, so
`kes update` installs the latest release without comparing, as upstream did
for a version it could not parse.

## Why not the obvious alternatives

- **Remove `kes update`.** It is a documented command; a binary installed from
  a Release should update from the Releases, signed, as `mc update` does
  (aursu/mc note 13).
- **Keep upstream's tag format.** A fork tag is the upstream release plus the
  fork's number (note 02); the date alone cannot order two fork releases of one
  upstream release.

## Tests

`cmd/kes/update_test.go`:
- tags accepted and refused: an upstream tag, `v0.21.0`, a path, a missing
  number, month 13, a `RELEASE.` prefix;
- order: N within one upstream time, then the time.

The download path runs once the first release has signed binaries.
