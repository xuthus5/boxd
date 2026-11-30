//go:build !linux && !darwin && !windows

package autostart

func newManager(string) (Manager, error) {
	return nil, ErrUnsupported
}
