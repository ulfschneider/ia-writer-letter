#!/bin/sh
# Runs all tests. Needs macOS with the Xcode command line tools.
cd "$(dirname "$0")/.." || exit 1
build=$(mktemp -d)
trap 'rm -rf "$build"' EXIT
swiftc test/run.swift -o "$build/run" && "$build/run" "$PWD"
