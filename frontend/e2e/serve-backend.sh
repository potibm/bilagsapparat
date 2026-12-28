#!/usr/bin/env bash
# Starts a backend with freshly generated test data for the README screenshots. It runs in its own working
# directory, so neither config.local.yaml, .env nor data/ of the development instance are used.
set -euo pipefail

e2e_dir="$(cd "$(dirname "$0")" && pwd)"
backend_dir="$e2e_dir/../../backend"
work_dir="$backend_dir/tmp/screenshots"

rm -rf "$work_dir"
mkdir -p "$work_dir/config"
cp "$e2e_dir/config.yaml" "$work_dir/config/config.yaml"

work_dir="$(cd "$work_dir" && pwd)"
(cd "$backend_dir" && go build -o "$work_dir/bilagsapparat" .)

cd "$work_dir"
./bilagsapparat database seed --test-data
exec ./bilagsapparat serve --port=4101
