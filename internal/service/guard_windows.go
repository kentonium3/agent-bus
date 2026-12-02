package service

import (
	"os"

	"golang.org/x/sys/windows"
)

func hasSingleLink(f *os.File) bool {
	var info windows.ByHandleFileInformation
	err := windows.GetFileInformationByHandle(windows.Handle(f.Fd()), &info)
	return err == nil && info.NumberOfLinks == 1
}
