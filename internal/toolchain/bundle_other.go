//go:build !windows || !amd64

package toolchain

// Only Windows amd64 embeds a downloader tool bundle in Phase 1.
func EnsureBundledTools() error { return nil }
