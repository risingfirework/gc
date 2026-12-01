//go:build !linux

package handler

func diskUsage(path string) (uint64, uint64, error) {
	return 0, 0, nil
}

func systemMemory() (uint64, uint64, error) {
	return 0, 0, nil
}
