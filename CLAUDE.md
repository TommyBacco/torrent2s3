# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Initialize (requires go.mod — not yet present)
go mod init github.com/yourusername/torrent2s3

# Build
go build -o torrent2s3 .

# Run
go run . download -r <remote> -b <bucket> "<magnet-link>"

# Vet / lint
go vet ./...

# Test
go test ./...
go test ./internal/downloader/...   # single package
```

External dependencies required at runtime: `aria2c` and `rclone`.

## Architecture

### File layout (intended vs. current)

The import paths in `main.go` define the intended structure, but **all files currently sit flat in the repo root** — this is a known incomplete state that needs to be reorganized:

```
# Intended layout (matches import paths):
main.go                          → package main
cmd/
  root.go                        → package cmd  (Cobra root + viper config)
  download.go                    → package cmd  (download/upload/cleanup orchestration)
internal/
  downloader/downloader.go       → package downloader
  uploader/uploader.go           → package uploader
  cleanup/cleanup.go             → package cleanup
```

Before the project builds, files must be moved to match these paths and a `go.mod` must be created.

### Data flow

`download` command → `downloader.Download()` (aria2c) → `uploader.Upload()` (rclone copy) → `cleanup.Run()` (os.RemoveAll)

Each internal package is a thin wrapper around a single external binary:
- **downloader**: shells out to `aria2c` with hardcoded flags (4 connections, no file allocation, 10s summary interval)
- **uploader**: shells out to `rclone copy` with 64 MB chunks and 4 concurrent transfers; also exposes `CheckRemote()` and `ListUploaded()`
- **cleanup**: single `os.RemoveAll` call on the temp dir

### Configuration precedence

CLI flags → config file (`~/.torrent2s3.yaml`) → env vars (`TORRENT2S3_*`)  
Viper binds flags to keys: `remote`, `bucket`, `path`, `dir`, `seed_time`.

### Known code issues

- `check` subcommand (download.go) uses `os.LookupEnv("PATH")` instead of `exec.LookPath(bin)` — binary detection is broken.
- `ul.ListUploaded()` call at the end of `runDownload` has unreachable body (`if err == nil { _ = err }`).
