#!/usr/bin/env bash

set -o pipefail

CGO_ENABLED=1 go test -mod=vendor -v ./...

echo
echo
echo "Running tests with CGO_ENABLED=0"
echo
echo
CGO_ENABLED=0 go test -mod=vendor -v ./...
