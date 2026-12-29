//go:build freebsd

package sshkeys

import "errors"

var errNotSupported = errors.New("ssh keys are managed by the firewall on FreeBSD")

type freebsdProvisioner struct{}

// New returns a stub for FreeBSD.
func New() Provisioner { return freebsdProvisioner{} }

func (freebsdProvisioner) Provision(string, []string) (*Result, error) { return nil, errNotSupported }
func (freebsdProvisioner) Remove(string, []string) (*RemoveResult, error) {
	return nil, errNotSupported
}
func (freebsdProvisioner) List(string) ([]string, error) { return nil, errNotSupported }
