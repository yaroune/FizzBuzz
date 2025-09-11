package healthz

import (
	"context"

	"github.com/yaroune/fizz-buzz/gen/healthz"
)

type healthzSrvc struct {
}

// NewHealthz returns the healthz service implementation
func NewHealthz() healthz.Service {
	return &healthzSrvc{}
}

// GetHealthz returns the health status of the service
func (s *healthzSrvc) GetHealthz(context.Context) (res string, err error) {
	res = "OK!"
	return
}
