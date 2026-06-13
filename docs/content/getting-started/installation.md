---
title: "Installation"
description: "Install cs231n from a release, with go install, or from source."
weight: 20
---

## Prebuilt binaries

Every [release](https://github.com/tamnd/cs231n-cli/releases) carries archives for Linux, macOS,
and Windows on amd64 and arm64, plus deb, rpm, and apk packages for Linux.
Download, unpack, put `cs231n` on your `PATH`, done. The `checksums.txt`
on each release is signed with keyless [cosign](https://docs.sigstore.dev/) if
you want to verify before running.

## With Go

```bash
go install github.com/tamnd/cs231n-cli/cmd/cs231n@latest
```

That puts `cs231n` in `$(go env GOPATH)/bin`, which is `~/go/bin` unless
you moved it. Make sure that directory is on your `PATH`.

## From source

```bash
git clone https://github.com/tamnd/cs231n-cli
cd cs231n-cli
make build        # produces ./bin/cs231n
./bin/cs231n version
```

## Container image

```bash
docker run --rm ghcr.io/tamnd/cs231n:latest --help
```

## Checking the install

```bash
cs231n version
```

prints the version and exits.
