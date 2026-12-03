//go:build !linux && !darwin

package launcher

func ownedDirectory(string) bool                 { return false }
func trustedHome(string) bool                    { return false }
func trustedLaunchEntry(string, bool, bool) bool { return false }
