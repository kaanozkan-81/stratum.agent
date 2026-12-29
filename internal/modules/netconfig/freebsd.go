//go:build freebsd

package netconfig

import (
	"context"

	"go.uber.org/zap"

	"github.com/plusclouds/ubuntu-agent/pkg/isoconfig"
)

// On FreeBSD the firewall (pfSense, Stratum FW) sets its network ports itself.
type freebsdConfigurer struct{}

// New returns a stub for FreeBSD: every adapter is left as it is.
func New(_ CommandRunner, _ *zap.Logger) Configurer { return freebsdConfigurer{} }

func (freebsdConfigurer) Configure(_ context.Context, nic isoconfig.VirtualNetworkCard) (*Result, error) {
	return unmanagedResult(nic, "", "network ports are set by the firewall on FreeBSD"), nil
}
