//go:build !linux && !windows

package relay

import "syscall"

// control dials plainly: this system has no exit mode to pass.
func (Bypass) control(_, _ string, _ syscall.RawConn) error { return nil }
