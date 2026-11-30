#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"
TAG=$(tr -d '\r\n' < VERSION)
[[ "$TAG" =~ ^v[0-9]+\.[0-9]+\.[0-9]+-plus86-e911\.[0-9]+$ ]] || { echo "Invalid custom release VERSION" >&2; exit 1; }
VERSION="${TAG#v}"
BUILD_TIME=$(git show -s --format=%cI HEAD)
OUTPUT="$ROOT/build/release"
mkdir -p "$OUTPUT"
for arch in amd64 386 arm64 armv7; do
    goarch="$arch"; goarm=""
    if [ "$arch" = armv7 ]; then goarch=arm; goarm=7; fi
    CGO_ENABLED=0 GOOS=linux GOARCH="$goarch" GOARM="$goarm" go build -trimpath \
        -ldflags "-s -w -X vocat/internal/buildinfo.Version=$VERSION -X vocat/internal/buildinfo.BuildTime=$BUILD_TIME" \
        -o "$OUTPUT/vocat-linux-$arch" ./cmd/vocat
    chmod 0755 "$OUTPUT/vocat-linux-$arch"
    if readelf -l "$OUTPUT/vocat-linux-$arch" | grep -q 'Requesting program interpreter'; then
        echo "Release unexpectedly requires a dynamic loader: $arch" >&2; exit 1
    fi
done
case "$(uname -m)" in
    x86_64) "$OUTPUT/vocat-linux-amd64" version ;;
    aarch64|arm64) "$OUTPUT/vocat-linux-arm64" version ;;
esac
STAGE=$(mktemp -d)
trap 'rm -rf -- "$STAGE"' EXIT
for variant in arm64 all; do
    bundle="$STAGE/$variant/vocat-install"
    mkdir -p "$bundle"
    cp scripts/install.sh "$bundle/installer.sh"
    cp scripts/install-bundle.sh "$bundle/install.sh"
    cp docs/INSTALL_PLUS86.md "$bundle/README.md"
    printf '%s\n' "$TAG" > "$bundle/VERSION"
    if [ "$variant" = all ]; then cp "$OUTPUT"/vocat-linux-* "$bundle/"; else cp "$OUTPUT/vocat-linux-arm64" "$bundle/"; fi
    chmod 0755 "$bundle/install.sh" "$bundle/installer.sh"
    (
        cd "$bundle"
        sha256sum VERSION README.md install.sh installer.sh vocat-linux-* > SHA256SUMS
        sha256sum -c SHA256SUMS
    )
    tar -C "$STAGE/$variant" -czf "$OUTPUT/vocat-$TAG-linux-$variant.tar.gz" vocat-install
done
cp scripts/install.sh "$OUTPUT/install.sh"
printf '%s\n' "$TAG" > "$OUTPUT/VERSION"
(
    cd "$OUTPUT"
    sha256sum vocat-linux-* "vocat-$TAG-linux-arm64.tar.gz" "vocat-$TAG-linux-all.tar.gz" install.sh VERSION > SHA256SUMS
    sha256sum -c SHA256SUMS
)
