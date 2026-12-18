//go:build windows

package main

import (
	"errors"
	"syscall"
)

const (
	wsaECONNREFUSED syscall.Errno = 10061
	wsaEHOSTUNREACH syscall.Errno = 10065
	wsaENETUNREACH  syscall.Errno = 10051
)

func isDialOffline(err error) bool {
	var errno syscall.Errno
	if !errors.As(err, &errno) {
		return false
	}
	switch errno {
	case wsaECONNREFUSED, wsaEHOSTUNREACH, wsaENETUNREACH:
		return true
	}
	return false
}
