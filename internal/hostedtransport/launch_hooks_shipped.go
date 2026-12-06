//go:build !hostedintegration && (linux || darwin)

package hostedtransport

func beforeLaunchWrite([]byte, *createResult) error { return nil }
func afterLaunchWrite()                             {}
