package releasefixture

import (
	"os/exec"
	"unsafe"

	"golang.org/x/sys/windows"
)

// RunChild makes a forwarded controller exit if Task Scheduler kills its wrapper.
func RunChild(child *exec.Cmd, controllerRun bool) error {
	if controllerRun {
		job, err := windows.CreateJobObject(nil, nil)
		if err != nil {
			return err
		}
		var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
		limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
		_, err = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
			uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits)))
		if err == nil {
			err = windows.AssignProcessToJobObject(job, windows.CurrentProcess())
		}
		if err != nil {
			windows.CloseHandle(job)
			return err
		}
		// The OS closes the job handle when the fixture exits. Closing it here
		// would terminate the fixture itself before it can return the exit code.
	}
	return child.Run()
}
