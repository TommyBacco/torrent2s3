package cleanup

import (
	"fmt"
	"os"
)

// Cleaner removes a local directory.
type Cleaner struct {
	dir string
}

// New creates a new Cleaner for the given directory.
func New(dir string) *Cleaner {
	return &Cleaner{dir: dir}
}

// Run removes the directory and all its contents.
func (c *Cleaner) Run() error {
	if _, err := os.Stat(c.dir); os.IsNotExist(err) {
		return nil // nothing to clean
	}
	if err := os.RemoveAll(c.dir); err != nil {
		return fmt.Errorf("failed to remove %q: %w", c.dir, err)
	}
	return nil
}
