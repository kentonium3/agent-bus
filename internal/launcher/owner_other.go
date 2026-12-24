//go:build !linux && !darwin

package launcher

import "os"

func ownedDirectory(string) bool                       { return false }
func trustedHome(string) bool                          { return false }
func trustedLaunchEntry(string, bool, bool) bool       { return false }
func launchEntry(string, bool, bool, os.FileMode) bool { return false }
func launchOwner(os.FileInfo) bool                     { return false }
func hostedPathOwner(os.FileInfo) string               { return "" }
func hostedSingleLink(os.FileInfo) bool                { return false }
