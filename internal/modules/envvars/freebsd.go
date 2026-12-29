//go:build freebsd

package envvars

import (
	"context"
	"errors"

	"go.uber.org/zap"
)

var errNotSupported = errors.New("environment variables are not supported on FreeBSD")

type freebsdManager struct{}

// New returns a stub for FreeBSD.
func New(_ *zap.Logger) Manager { return freebsdManager{} }

func (freebsdManager) Set(context.Context, string, string) (*Result, error) {
	return nil, errNotSupported
}
func (freebsdManager) Unset(context.Context, string) (*Result, error)  { return nil, errNotSupported }
func (freebsdManager) List(context.Context) (map[string]string, error) { return nil, errNotSupported }
