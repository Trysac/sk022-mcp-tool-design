#!/bin/sh
# Local gate: format, vet, build and the full Go test suite.
set -e
cd "$(dirname "$0")/.."
test -z "$(gofmt -l .)" || { echo "gofmt needed"; gofmt -l .; exit 1; }
go vet ./...
go build -o bin/mtd .
go test ./... -count=1
sh skill/mcp-tool-design/scripts/review.sh testdata/generic.json >/dev/null && { echo "lite review should fail on generic.json"; exit 1; } || true
sh skill/mcp-tool-design/scripts/review.sh testdata/good.json >/dev/null
echo "check ok"
