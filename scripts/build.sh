#!/usr/bin/env bash

set -xeuo

platforms=(
    "windows-amd64"
    "windows-arm64"
    "darwin-amd64"
    "darwin-arm64"
    "linux-386"
    "linux-amd64"
    "linux-arm"
    "linux-arm64"
)

packages=(
    gfxcrunch
)

mkdir -p .build/out

for platform in "${platforms[@]}"; do
    export GOOS="${platform%%-*}"
    export GOARCH="${platform#*-}"
    
    binext=""
    if test "$GOOS" == "windows"; then
        binext=".exe"
    fi

    mkdir -p ".build/$platform/nestools"

    for package in "${packages[@]}"; do
        echo "build $package for $platform"
        go build -o ".build/$platform/nestools/$package$binext" ./$package
    done

    tar -C .build/$platform -cf .build/out/$platform.tar.gz nestools
done
