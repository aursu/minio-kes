#!/usr/bin/env bash
# Smoke test of a KES release image: KES with a file key store and a policy
# for MinIO, the kes CLI against it, and a MinIO server that encrypts and
# reads an object through it (SSE-KMS). fork/notes/02-release-build.md.
#
# Usage: image-smoke.sh <kes image>
#
# Everything runs in containers that share the KES container's network
# namespace (127.0.0.1); files pass through a docker volume, not a bind
# mount, so the test runs the same against a remote docker context.
# MINIO_IMAGE and MC_IMAGE choose the fork releases it runs against.
set -euo pipefail

readonly KES_IMAGE="${1:?usage: image-smoke.sh <kes image>}"
readonly MINIO_IMAGE="${MINIO_IMAGE:-ghcr.io/aursu/minio:RELEASE.2026-12-17T22-36-52Z.aursu.17}"
readonly MC_IMAGE="${MC_IMAGE:-ghcr.io/aursu/mc:RELEASE.2026-12-15T01-27-25Z.aursu.9}"

readonly NAME="kes-smoke-$$"
readonly VOLUME="$NAME"
readonly ROOT_USER=smokeadmin
readonly ROOT_PASSWORD="smoke-$$-$RANDOM$RANDOM"

log() { printf 'image-smoke: %s\n' "$*"; }
die() {
	printf 'image-smoke: FAIL: %s\n' "$*" >&2
	for c in "$NAME" "$NAME-minio"; do
		docker logs --tail 40 "$c" >&2 2>&1 || true
	done
	exit 1
}

cleanup() {
	docker rm -f "$NAME-minio" "$NAME" "$NAME-files" >/dev/null 2>&1 || true
	docker volume rm "$VOLUME" >/dev/null 2>&1 || true
}
trap cleanup EXIT

# kes <args>: the kes CLI of the image under test, next to the server.
kes() {
	docker run --rm --network "container:$NAME" -v "$VOLUME:/w" \
		-e KES_SERVER=https://127.0.0.1:7373 -e KES_API_KEY="$ADMIN_KEY" \
		"$KES_IMAGE" "$@"
}

mc() {
	docker run --rm -i --network "container:$NAME" \
		-e MC_HOST_smoke="http://$ROOT_USER:$ROOT_PASSWORD@127.0.0.1:9000" \
		"$MC_IMAGE" "$@"
}

# new_key: an API key and its identity, "<key> <identity>".
new_key() {
	docker run --rm "$KES_IMAGE" identity new |
		awk '$1 ~ /^kes:v1:/ { key = $1 } $1 ~ /^[0-9a-f]{64}$/ { id = $1 } END { print key, id }'
}

main() {
	docker volume create "$VOLUME" >/dev/null

	log "kes: $(docker run --rm "$KES_IMAGE" --version | head -n 1)"

	# The server's certificate, for 127.0.0.1; MinIO trusts it as its CA.
	docker run --rm -v "$VOLUME:/w" "$KES_IMAGE" identity new \
		--key /w/server.key --cert /w/server.cert --ip 127.0.0.1 localhost >/dev/null

	local admin minio
	admin="$(new_key)"
	minio="$(new_key)"
	ADMIN_KEY="${admin% *}"
	local minio_key="${minio% *}" minio_id="${minio#* }"
	[[ $ADMIN_KEY == kes:v1:* && $minio_key == kes:v1:* && ${#minio_id} == 64 ]] ||
		die "kes identity new gave no API key and identity"

	local config
	config="$(mktemp)"
	cat >"$config" <<EOF
address: 0.0.0.0:7373
admin:
  identity: ${admin#* }
tls:
  key: /w/server.key
  cert: /w/server.cert
policy:
  minio:
    allow:
    - /v1/key/create/*
    - /v1/key/generate/*
    - /v1/key/decrypt/*
    - /v1/key/bulk/decrypt
    - /v1/key/list/*
    - /v1/status
    - /v1/metrics
    - /v1/log/audit
    - /v1/log/error
    identities:
    - $minio_id
keystore:
  fs:
    path: /w/keys
EOF
	docker create --name "$NAME-files" -v "$VOLUME:/w" "$KES_IMAGE" >/dev/null
	docker cp "$config" "$NAME-files:/w/config.yaml"
	rm -f "$config"

	docker run -d --name "$NAME" -v "$VOLUME:/w" "$KES_IMAGE" \
		server --config /w/config.yaml >/dev/null

	local i
	for ((i = 0; i < 30; i++)); do
		kes status -k >/dev/null 2>&1 && break
		sleep 1
	done
	kes status -k || die "KES did not come up"

	kes key create -k minio-default-key || die "kes key create"
	kes key ls -k | grep -q minio-default-key || die "kes key ls does not list minio-default-key"
	log "kes CLI: key created and listed"

	docker run -d --name "$NAME-minio" --network "container:$NAME" -v "$VOLUME:/w" \
		-e MINIO_ROOT_USER="$ROOT_USER" -e MINIO_ROOT_PASSWORD="$ROOT_PASSWORD" \
		-e MINIO_KMS_KES_ENDPOINT=https://127.0.0.1:7373 \
		-e MINIO_KMS_KES_API_KEY="$minio_key" \
		-e MINIO_KMS_KES_KEY_NAME=minio-default-key \
		-e MINIO_KMS_KES_CAPATH=/w/server.cert \
		"$MINIO_IMAGE" server /data >/dev/null

	for ((i = 0; i < 60; i++)); do
		mc ready smoke >/dev/null 2>&1 && break
		sleep 1
	done
	mc ready smoke >/dev/null 2>&1 || die "MinIO did not come up"

	mc admin kms key status smoke || die "MinIO cannot use the KES key"
	mc mb smoke/sse >/dev/null
	mc encrypt set sse-kms minio-default-key smoke/sse >/dev/null

	local data="image-smoke $NAME $RANDOM"
	printf '%s' "$data" | mc pipe smoke/sse/object >/dev/null
	mc stat --json smoke/sse/object | grep -q '"aws:kms"' ||
		die "the object is not encrypted with SSE-KMS"
	[[ $(mc cat smoke/sse/object) == "$data" ]] || die "the object reads back different"
	log "MinIO: object written with SSE-KMS through KES and read back"
	log "OK"
}

main "$@"
