// Copyright (c) Tailscale Inc & AUTHORS
// SPDX-License-Identifier: BSD-3-Clause

//go:build ios

package netns

import (
	"fmt"
	"sync"
	"syscall"

	"github.com/sagernet/tailscale/net/netmon"
	"github.com/sagernet/tailscale/types/logger"
)

var (
	iosProtectFuncMu sync.Mutex
	iosProtectFunc   func(fd int) error
)

// SetIOSProtectFunc registers a func called for every outbound socket on iOS.
// The func should call setsockopt(IP_BOUND_IF) to bind to the physical interface,
// bypassing the VPN tunnel. A nil func disables the hook.
func SetIOSProtectFunc(f func(fd int) error) {
	iosProtectFuncMu.Lock()
	defer iosProtectFuncMu.Unlock()
	iosProtectFunc = f
}

func control(logger.Logf, *netmon.Monitor) func(network, address string, c syscall.RawConn) error {
	return controlC
}

func controlC(network, address string, c syscall.RawConn) error {
	var sockErr error
	err := c.Control(func(fd uintptr) {
		iosProtectFuncMu.Lock()
		f := iosProtectFunc
		iosProtectFuncMu.Unlock()
		if f != nil {
			sockErr = f(int(fd))
		}
	})
	if err != nil {
		return fmt.Errorf("RawConn.Control on %T: %w", c, err)
	}
	return sockErr
}

func UseSocketMark() bool {
	return false
}
