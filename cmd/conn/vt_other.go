//go:build !windows

package main

// enableVirtualTerminal is a no-op outside Windows, where ANSI escapes are
// handled by the terminal itself.
func enableVirtualTerminal() bool { return true }
