package fizzbuzz

import (
	"context"
	"fmt"

	"github.com/yaroune/fizz-buzz/gen/fizzbuzz"
)

type fizzbuzzSrvc struct {
}

// NewFizzBuzz returns the fizzbuzz service implementation.
func NewFizzBuzz() fizzbuzz.Service {
	return &fizzbuzzSrvc{}
}

// GetFizzBuzz implements fizzbuzz.
func (s *fizzbuzzSrvc) GetFizzBuzz(ctx context.Context, p *fizzbuzz.GetFizzBuzzRequest) (res []string, err error) {
	for i := 1; i <= p.Limit; i++ {
		switch {
		case i%p.Int1 == 0 && i%p.Int2 == 0:
			res = append(res, fmt.Sprintf("%s%s", p.Str1, p.Str2))
		case i%p.Int1 == 0:
			res = append(res, p.Str1)
		case i%p.Int2 == 0:
			res = append(res, p.Str2)
		default:
			res = append(res, fmt.Sprintf("%d", i))
		}
	}
	return
}
