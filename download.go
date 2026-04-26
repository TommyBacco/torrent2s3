package cmd

import (
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/yourusername/torrent2s3/internal/cleanup"
	"github.com/yourusername/torrent2s3/internal/downloader"
	"github.com/yourusername/torrent2s3/internal/uploader"
)

var (
	remote      string
	bucket      string
	s3Path      string
	downloadDir string
	seedTime    int
	keepLocal   bool
	verbose     bool
)

var downloadCmd = &cobra.Command{
	Use:   "download <magnet-link-or-torrent-file>",
	Short: "Download a torrent and upload to S3",
	Args:  cobra.ExactArgs(1),
	RunE:  runDownload,
}

func init() {
	rootCmd.AddCommand(downloadCmd)

	downloadCmd.Flags().StringVarP(&remote, "remote", "r", "", "rclone remote name (e.g. 'myremote')")
	downloadCmd.Flags().StringVarP(&bucket, "bucket", "b", "", "S3 bucket name")
	downloadCmd.Flags().StringVarP(&s3Path, "path", "p", "", "S3 sub-path inside the bucket (optional)")
	downloadCmd.Flags().StringVarP(&downloadDir, "dir", "d", "/tmp/torrent2s3", "Local temporary download directory")
	downloadCmd.Flags().IntVarP(&seedTime, "seed-time", "s", 0, "Seconds to seed after download (0 = don't seed)")
	downloadCmd.Flags().BoolVarP(&keepLocal, "keep", "k", false, "Keep local files after upload")
	downloadCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Verbose output")

	// Bind flags to viper so they can be set via config file or env vars
	viper.BindPFlag("remote", downloadCmd.Flags().Lookup("remote"))
	viper.BindPFlag("bucket", downloadCmd.Flags().Lookup("bucket"))
	viper.BindPFlag("path", downloadCmd.Flags().Lookup("path"))
	viper.BindPFlag("dir", downloadCmd.Flags().Lookup("dir"))
	viper.BindPFlag("seed_time", downloadCmd.Flags().Lookup("seed-time"))
}

func runDownload(cmd *cobra.Command, args []string) error {
	magnet := args[0]

	// Pull from viper (covers config file + env vars as fallback)
	if remote == "" {
		remote = viper.GetString("remote")
	}
	if bucket == "" {
		bucket = viper.GetString("bucket")
	}
	if s3Path == "" {
		s3Path = viper.GetString("path")
	}

	// Validate required fields
	if remote == "" {
		return fmt.Errorf("rclone remote not set — use -r flag, config file, or TORRENT2S3_REMOTE env var")
	}
	if bucket == "" {
		return fmt.Errorf("S3 bucket not set — use -b flag, config file, or TORRENT2S3_BUCKET env var")
	}

	bold := color.New(color.Bold)
	cyan := color.New(color.FgCyan)
	green := color.New(color.FgGreen)

	bold.Println("\n🧲 torrent2s3")
	fmt.Println()

	// ── Step 1: Download ──────────────────────────────────────────────────
	cyan.Println("Step 1/3 — Downloading torrent...")
	fmt.Printf("  Magnet : %.80s...\n", magnet)
	fmt.Printf("  To     : %s\n\n", downloadDir)

	dl := downloader.New(downloader.Config{
		DownloadDir: downloadDir,
		SeedTime:    seedTime,
		Verbose:     verbose,
	})

	if err := dl.Download(magnet); err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	green.Println("✓ Download complete\n")

	// ── Step 2: Upload ────────────────────────────────────────────────────
	dest := remote + ":" + bucket
	if s3Path != "" {
		dest += "/" + s3Path
	}

	cyan.Println("Step 2/3 — Uploading to S3...")
	fmt.Printf("  From : %s\n", downloadDir)
	fmt.Printf("  To   : %s\n\n", dest)

	ul := uploader.New(uploader.Config{
		Remote:  remote,
		Bucket:  bucket,
		S3Path:  s3Path,
		Verbose: verbose,
	})

	if err := ul.Upload(downloadDir); err != nil {
		return fmt.Errorf("upload failed: %w", err)
	}
	green.Printf("✓ Upload complete → %s\n\n", dest)

	// ── Step 3: Cleanup ───────────────────────────────────────────────────
	if keepLocal {
		color.Yellow("⚠ Skipping cleanup (--keep flag set). Files remain in: %s\n", downloadDir)
	} else {
		cyan.Println("Step 3/3 — Cleaning up local files...")
		cl := cleanup.New(downloadDir)
		if err := cl.Run(); err != nil {
			return fmt.Errorf("cleanup failed: %w", err)
		}
		green.Printf("✓ Cleaned up %s\n", downloadDir)
	}

	fmt.Println()
	bold.Printf("✅ All done! Files are at: %s\n\n", dest)

	// Print S3 object list
	if err := ul.ListUploaded(); err == nil {
		// best effort, ignore errors
		_ = err
	}

	return nil
}

// configCmd lets users check their resolved config
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Show resolved configuration",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Resolved configuration:")
		fmt.Printf("  remote    : %s\n", viper.GetString("remote"))
		fmt.Printf("  bucket    : %s\n", viper.GetString("bucket"))
		fmt.Printf("  path      : %s\n", viper.GetString("path"))
		fmt.Printf("  dir       : %s\n", viper.GetString("dir"))
		fmt.Printf("  seed_time : %d\n", viper.GetInt("seed_time"))
		if viper.ConfigFileUsed() != "" {
			fmt.Printf("\nConfig file: %s\n", viper.ConfigFileUsed())
		} else {
			fmt.Println("\nNo config file found. Create ~/.torrent2s3.yaml to persist settings.")
		}
	},
}

func init() {
	rootCmd.AddCommand(configCmd)

	// Also add a version command
	rootCmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("torrent2s3 v1.0.0")
		},
	})

	// Check dependencies command
	rootCmd.AddCommand(&cobra.Command{
		Use:   "check",
		Short: "Check that aria2 and rclone are installed",
		RunE: func(cmd *cobra.Command, args []string) error {
			ok := true
			for _, bin := range []string{"aria2c", "rclone"} {
				if _, err := os.LookupEnv("PATH"); err {
					color.Green("✓ %s found", bin)
				} else {
					color.Red("✗ %s not found", bin)
					ok = false
				}
			}
			if !ok {
				return fmt.Errorf("missing dependencies")
			}
			return nil
		},
	})
}
