package uploader

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Config holds uploader settings.
type Config struct {
	Remote  string
	Bucket  string
	S3Path  string
	Verbose bool
}

// Uploader wraps rclone.
type Uploader struct {
	cfg  Config
	dest string
}

// New creates a new Uploader and validates rclone is available.
func New(cfg Config) *Uploader {
	dest := cfg.Remote + ":" + cfg.Bucket
	if cfg.S3Path != "" {
		dest += "/" + strings.TrimPrefix(cfg.S3Path, "/")
	}
	return &Uploader{cfg: cfg, dest: dest}
}

// CheckRemote verifies the rclone remote is accessible.
func (u *Uploader) CheckRemote() error {
	if _, err := exec.LookPath("rclone"); err != nil {
		return fmt.Errorf("rclone not found — install from: https://rclone.org/install/")
	}

	cmd := exec.Command("rclone", "lsd", u.cfg.Remote+":")
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("rclone remote %q not accessible — run: rclone config", u.cfg.Remote)
	}
	return nil
}

// Upload copies localDir to the configured S3 destination.
func (u *Uploader) Upload(localDir string) error {
	if err := u.CheckRemote(); err != nil {
		return err
	}

	args := []string{
		"copy",
		localDir,
		u.dest,
		"--progress",
		"--transfers=4",
		"--s3-chunk-size=64M",
		"--s3-upload-concurrency=4",
		"--stats=5s",
	}

	if u.cfg.Verbose {
		args = append(args, "--verbose")
	}

	cmd := exec.Command("rclone", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("rclone copy failed: %w", err)
	}

	return nil
}

// ListUploaded prints uploaded files in the destination.
func (u *Uploader) ListUploaded() error {
	cmd := exec.Command("rclone", "ls", u.dest)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
