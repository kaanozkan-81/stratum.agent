//go:build freebsd

package cron

import (
	"context"
	"errors"
)

type freebsdLister struct{}

// New returns a stub for FreeBSD.
func New() Lister { return freebsdLister{} }

func (freebsdLister) List(context.Context) ([]Job, error) {
	return nil, errors.New("cron.list is not supported on FreeBSD")
}
