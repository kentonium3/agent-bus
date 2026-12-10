//go:build hostedintegration && (linux || darwin)

package hostedtransport

// BeforeLaunchWrite observes the launch payload and decode target or refuses the write.
var BeforeLaunchWrite func([]byte, *createResult) error

// AfterLaunchWrite interrupts the tagged fixture after the launch write.
var AfterLaunchWrite func()

func beforeLaunchWrite(payload []byte, result *createResult) error {
	if BeforeLaunchWrite != nil {
		return BeforeLaunchWrite(payload, result)
	}
	return nil
}

func afterLaunchWrite() {
	if AfterLaunchWrite != nil {
		AfterLaunchWrite()
	}
}
