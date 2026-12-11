package main

import "golang.org/x/sys/unix"

const pairGetMode, pairSetAndFlush = unix.TCGETS, unix.TCSETSF
