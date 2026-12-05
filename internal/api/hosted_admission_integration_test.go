//go:build hostedintegration && (linux || darwin)

package api

func init() { hostedCloseoutTestBuild = true }
