package cli

import "os"

// replace moves the running executable aside, which Windows allows, since it
// does not allow writing over it. sweep deletes what was left the next time.
func replace(fresh, target string) error {
	old := target + ".old"
	os.Remove(old)
	if err := os.Rename(target, old); err != nil {
		return err
	}
	if err := os.Rename(fresh, target); err != nil {
		os.Rename(old, target)
		return err
	}
	return nil
}

func sweep() {
	if exe, err := updateTarget(); err == nil {
		os.Remove(exe + ".old")
	}
}
