// Command lifetarget gives the wrapper a short or cancelable synthetic child.
package main

import (
	"os"
	"strconv"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/run/testdata/bearerpkg/processlog"
)

func main() {
	if len(os.Args) == 5 && os.Args[4] == "long" {
		path := processlog.BesideExecutable("child.pid")
		if err := os.WriteFile(path+".tmp", []byte(strconv.Itoa(os.Getpid())), 0600); err != nil {
			os.Exit(1)
		}
		if err := os.Rename(path+".tmp", path); err != nil {
			os.Exit(1)
		}
		time.Sleep(15 * time.Second)
		return
	}
	time.Sleep(100 * time.Millisecond)
}
