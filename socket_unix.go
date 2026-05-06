//go:build !windows

package main

import (
	"net"
	"syscall"
)

func setSocketOpts(lc *net.ListenConfig) {
	lc.Control = func(network, address string, c syscall.RawConn) error {
		var opErr error
		err := c.Control(func(fd uintptr) {
			opErr = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1)
		})
		if err != nil {
			return err
		}
		return opErr
	}
}
