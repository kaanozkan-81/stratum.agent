//go:build freebsd

package identity

import (
	"context"
	"errors"
)

// On FreeBSD the firewall (pfSense, Stratum FW) keeps the accounts itself.
type freebsdSetter struct{}

// New returns a stub for FreeBSD.
func New(_ CommandRunner) PasswordSetter { return freebsdSetter{} }

func (freebsdSetter) SetPassword(context.Context, string, string) (*Result, error) {
	return nil, errors.New("identity.set_password is not supported on FreeBSD (pfsense.set_password, stratum.set_password)")
}
