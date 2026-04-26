package downloader

import (
	"fmt"
	"os"
	"os/exec"
)

// Config holds downloader settings.
type Config struct {
	DownloadDir string
	SeedTime    int
	Verbose     bool
}

// Downloader wraps aria2c.
type Downloader struct {
	cfg Config
}

// New creates a new Downloader.
func New(cfg Config) *Downloader {
	return &Downloader{cfg: cfg}
}

// Download runs aria2c for the given magnet link or torrent file/URL.
func (d *Downloader) Download(source string) error {
	if _, err := exec.LookPath("aria2c"); err != nil {
		return fmt.Errorf("aria2c not found — install with: sudo apt install aria2  (or: brew install aria2)")
	}

	if err := os.MkdirAll(d.cfg.DownloadDir, 0o755); err != nil {
		return fmt.Errorf("could not create download dir %q: %w", d.cfg.DownloadDir, err)
	}

	args := []string{
		"--dir=" + d.cfg.DownloadDir,
		fmt.Sprintf("--seed-time=%d", d.cfg.SeedTime),
		"--summary-interval=10",
		"--file-allocation=none",
		"--max-connection-per-server=4",
		"--split=4",
		"--console-log-level=warn",
		"--human-readable=true",
	}

	if d.cfg.Verbose {
		args = append(args, "--console-log-level=info")
	}

	args = append(args, source)

	cmd := exec.Command("aria2c", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("aria2c exited with error: %w", err)
	}

	return nil
}
