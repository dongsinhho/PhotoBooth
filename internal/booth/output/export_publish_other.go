//go:build !windows && !linux

package output

import "os"

// Other platforms use hard-link publication as a conservative no-overwrite
// fallback. The supported desktop targets use native rename implementations.
func publishNoReplace(sourcePath, destinationPath string) error {
	if err := os.Link(sourcePath, destinationPath); err != nil {
		return err
	}
	return os.Remove(sourcePath)
}
