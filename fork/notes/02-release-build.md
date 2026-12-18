# 02 - release build: image, binaries, version, smoke test

## Problem

minio/kes is archived and published nothing after `2025-03-12T09-35-18Z`. Its
image is still on quay.io; docker.io denies it. Each consumer had its own
workaround:
- the Operator's default `spec.kes.image` and its tests use the quay image;
- aursu/minio's tests build KES from source at a pinned commit (its note 176).

Neither gets the updates of note 01.

## Change

- **`Dockerfile.release`** builds KES from this repository:
  - Go 1.27.5 and both Rocky Linux images pinned by digest, as in aursu/mc and
    aursu/operator;
  - target `dist`: `kes-linux-amd64` and `kes-linux-arm64`;
  - final image: the layout of `quay.io/minio/kes:2025-03-12T09-35-18Z`, so an
    image swap is the only change for the Operator. That is `/kes`, `/LICENSE`,
    `/CREDITS`, the CA bundle, port 7373, `ENTRYPOINT ["/kes"]`,
    `CMD ["kes"]`, root user.
- **Version.** KES took its version from the commit time (`vcs.time`). The
  fork's commits come after upstream's release, so that time would name no
  release. `internal/sys.ReleaseTag`, set with `-ldflags -X`, is the version
  when set: `kes --version` and the `/version` API show
  `2025-03-12T09-35-18Z.aursu.1`. The commit stays `vcs.revision`, so the build
  keeps `.git` in its context.
- **`fork/test/bin/image-smoke.sh`**:
  - KES with a file key store, its own TLS certificate and a policy for MinIO;
  - the `kes` CLI (`status`, `key create`, `key ls`) against it;
  - MinIO aursu.17 that writes an object with SSE-KMS through KES and reads it
    back (mc aursu.9).

  Files go through a docker volume, so the test runs the same on a runner and
  against a remote docker context.
- **`release-image.yml`**:
  - on a pull request into `fork`: build, version stamp, smoke test;
  - on a tag `<time>.aursu.<N>`: first check that `fork/releases/<tag>.md`
    exists, then the same, then push `:<tag>` and `:latest` (the checked
    image, not a rebuild), the GitHub Release and the binaries.
- **`github-release.yml`**: title and text from `fork/releases/<tag>.md`, the
  image digest from the registry; it refuses a tag that is not annotated, has
  no text or has no image.
- **`release-binaries.yml`**, taken from aursu/mc:
  - both binaries from the `dist` stage, each checked on its own
    architecture;
  - the amd64 binary must equal `/kes` of the published image byte for byte;
  - signed with minisign (secret `MINISIGN_SECRET_KEY`, key ID
    `2E3AFDFB5DE980EF`) and attached with `.sha256sum` and `.minisig`;
  - the download checked by the Release's own URL.

## Why not the obvious alternatives

- **Keep goreleaser.** It publishes to MinIO's registries and signs with a key
  on a MinIO workstation; the fork's releases follow the build the other forks
  use, one Dockerfile for the image and the binaries.
- **Version from a tag at the fork's commit time** (upstream's rule, tag =
  commit date). A tag would then not say which upstream release the code is,
  and the Operator and the docs name KES by that.
- **A new image layout (`/usr/bin/kes`, non-root).** The Operator and existing
  Tenants run the image with their own arguments; the same layout makes the
  swap safe. A different layout is a change of its own.

## Tests

On the build host:
- `docker build` with `RELEASE=2025-03-12T09-35-18Z.aursu.1`: `kes --version`
  gives `Version 2025-03-12T09-35-18Z.aursu.1 commit=<commit>`, Go 1.27.5;
  entrypoint, command and port as the quay image.
- `image-smoke.sh` against that image: KES up, key created and listed,
  `mc admin kms key status` encrypts and decrypts, an SSE-KMS object written
  and read back. OK.
