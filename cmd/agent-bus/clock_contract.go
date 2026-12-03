//go:build contractclock

package main

import "github.com/kentonium3/agent-bus/internal/contracttest/clockwire"

func init() {
	controllerConfig, commandClock, attachMain = clockwire.Candidate(controllerConfig, attachMain)
}
