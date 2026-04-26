# torrent2s3

Download a magnet link or `.torrent` file and upload it directly to S3, then clean up local storage.

## Install

**Homebrew (macOS/Linux)**
```bash
brew install yourusername/tap/torrent2s3
```

**apt (Debian/Ubuntu) — via GitHub releases**
```bash
curl -sL https://github.com/yourusername/torrent2s3/releases/latest/download/torrent2s3_linux_amd64.tar.gz \
  | tar xz && sudo mv torrent2s3 /usr/local/bin/
```

**From source**
```bash
go install github.com/yourusername/torrent2s3@latest
```

## Dependencies

Both are declared as Homebrew dependencies and installed automatically:
- [aria2](https://aria2.github.io/) — torrent download engine
- [rclone](https://rclone.org/) — S3 upload

To set up rclone for S3:
```bash
rclone config
```

## Usage

```bash
torrent2s3 download [OPTIONS] <magnet-link-or-torrent-file>
```

### Options

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--remote` | `-r` | | rclone remote name |
| `--bucket` | `-b` | | S3 bucket name |
| `--path` | `-p` | | Sub-path inside bucket |
| `--dir` | `-d` | `/tmp/torrent2s3` | Local temp directory |
| `--seed-time` | `-s` | `0` | Seconds to seed after download |
| `--keep` | `-k` | `false` | Keep local files after upload |
| `--verbose` | `-v` | `false` | Verbose output |

### Examples

```bash
# Basic
torrent2s3 download -r myremote -b my-bucket "magnet:?xt=urn:btih:..."

# Upload to a sub-path
torrent2s3 download -r myremote -b my-bucket -p movies "magnet:?xt=urn:btih:..."

# Keep local files
torrent2s3 download -r myremote -b my-bucket --keep "magnet:?xt=urn:btih:..."

# Use a .torrent file
torrent2s3 download -r myremote -b my-bucket ./file.torrent
```

## Configuration

Set defaults in `~/.torrent2s3.yaml` to avoid repeating flags:

```yaml
remote: myremote
bucket: my-bucket
path: downloads
dir: /tmp/torrent2s3
```

Or use environment variables (all prefixed `TORRENT2S3_`):

```bash
export TORRENT2S3_REMOTE=myremote
export TORRENT2S3_BUCKET=my-bucket
torrent2s3 download "magnet:?xt=urn:btih:..."
```

Check your resolved config at any time:
```bash
torrent2s3 config
```

## Distribution

This project uses [GoReleaser](https://goreleaser.com) for cross-platform builds.

```bash
# Install goreleaser
brew install goreleaser

# Cut a release (requires GITHUB_TOKEN)
goreleaser release --clean
```

This builds binaries for Linux/macOS/Windows (amd64 + arm64), publishes them to GitHub Releases, and updates your Homebrew tap automatically.
