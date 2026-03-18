# git2consul-sync

Maintained successor of the archived `git2consul-go` project.

This tool syncs configuration stored in Git into Consul KV.

## Status

Active maintenance.

## Origin

This project is derived from the archived upstream project:

- KohlsTechnology/git2consul-go

The original project is no longer maintained, so this repository continues the work with dependency updates, cleanup, and new features.

## Goals

- keep the project maintained
- update dependencies
- modernize build and release workflows
- improve observability
- add safer sync modes
- preserve compatibility where practical

## Features

- sync Git content to Consul KV
- JSON and YAML configuration
- polling mode
- dry-run mode
- structured logs
- release binaries with GoReleaser

## Quick start

```bash
git2consul-sync -config configs/config.example.yaml -once
```

## License

Original license notices are preserved.

## Migration branch notes

The `restore-runtime` branch is a transitional branch intended to reconnect
legacy runtime logic into the new `cmd/` + `internal/` layout.

Recommended validation steps:

```bash
go test ./...
go build ./...
make list-packages
```

