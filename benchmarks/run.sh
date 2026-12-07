#!/usr/bin/env bash
# Benchmarks this package against Laravel's Blade on PHP, rendering the same
# pages of the same views, five interleaved runs of each side, and redraws
# the cards in ../art from each scenario's median. Needs Go, PHP, and
# Composer.
set -euo pipefail

cd "$(dirname "$0")"
results="$(mktemp -d)"
trap 'rm -rf "$results"' EXIT

composer install --quiet --working-dir=php
for run in 1 2 3 4 5; do
  go run . run >"$results/go-$run.json"
  php -d opcache.enable_cli=1 -d opcache.jit=off php/bench.php >"$results/php-$run.json"
done
go run . chart "$results/go-*.json" "$results/php-*.json" ../art
