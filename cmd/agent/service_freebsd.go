//go:build freebsd

package main

// maybeRunAsService is a no-op on FreeBSD: rc.d runs the agent as a plain process.
func maybeRunAsService() (handled bool, err error) { return false, nil }
