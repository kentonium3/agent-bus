package main

import "golang.org/x/sys/unix"

const pairGetMode, pairSetAndFlush = unix.TIOCGETA, unix.TIOCSETAF
