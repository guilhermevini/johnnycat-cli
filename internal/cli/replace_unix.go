//go:build !windows

package cli

import "os"

// replace puts the new binary in place of the old one in one step: a process
// that is running keeps the file it opened.
func replace(fresh, target string) error { return os.Rename(fresh, target) }

func sweep() {}
