//go:build !linux && !darwin

package disk

// Free says the free space unknown on this system.
func Free(string) (free uint64, known bool, err error) {
	return 0, false, nil
}
