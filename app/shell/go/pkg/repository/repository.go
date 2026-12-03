// Package repository defines the content storage interface used by the
// shell HTTP server. Implementations: fs (local dir), safblob (SAF via
// @app-saf Unix socket), s3, etc.
package repository

import (
	"context"
	"errors"
	"time"
)

// Entry describes one file or directory in a listing.
type Entry struct {
	Path    string    // slash-separated, no leading slash
	IsDir   bool
	Size    int64
	ModTime time.Time
}

// RefreshResult is returned by Refresh.
type RefreshResult struct {
	Files   int
	Dirs    int
	Error   string
	Success bool
}

// ErrNotFound is returned by Get when the path does not exist.
var ErrNotFound = errors.New("repository: not found")

// Repository abstracts content storage. All paths are slash-separated
// relative to the root ("" is the root itself).
type Repository interface {
	// Get returns the file contents at path.
	Get(ctx context.Context, path string) ([]byte, error)

	// List returns immediate children of dir ("" is the root).
	List(ctx context.Context, dir string) ([]Entry, error)

	// Save writes data to path, creating parent dirs if needed.
	Save(ctx context.Context, path string, data []byte) error

	// Refresh rebuilds any cached index. For filesystem repos it is a no-op.
	Refresh() RefreshResult

	// LastModified returns the most recent modification time seen.
	LastModified() time.Time

	// Close releases resources.
	Close() error
}
