#!/usr/bin/env bash
# Entry point shipped as install.sh in the downloadable Linux bundle.
set -euo pipefail
BUNDLE_DIR=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
cd "$BUNDLE_DIR"
for required in VERSION SHA256SUMS installer.sh; do
    [ -f "$required" ] || { echo "Missing bundle file: $required" >&2; exit 1; }
done
# Check the installer as well as every bundled executable before running it.
sha256sum -c SHA256SUMS || { echo "Bundle verification failed." >&2; exit 1; }
export VOCAT_LOCAL_DIR="$BUNDLE_DIR"
export VOCAT_REPO="qingchanyo/Vocat-cancels-SMS"
exec bash "$BUNDLE_DIR/installer.sh" "$@"
