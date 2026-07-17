//go:build !windows

package readiness

func lookupPortOwner(port int) (int, string) {
	return 0, "Unknown Process"
}
