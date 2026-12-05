//go:build !windows && !darwin

package filemanager

import "os/exec"

func openDirectory(path string) error {
	return exec.Command("xdg-open", path).Start()
}
