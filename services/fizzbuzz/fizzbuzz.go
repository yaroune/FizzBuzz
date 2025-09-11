package fizzbuzz

import (
	"context"
	"fmt"
	"sync"

	"github.com/yaroune/fizz-buzz/gen/fizzbuzz"
)

const MaxLimit = 10000

type fizzbuzzSrvc struct {
}

// NewFizzBuzz returns the fizzbuzz service implementation.
func NewFizzBuzz() fizzbuzz.Service {
	return &fizzbuzzSrvc{}
}

// StatsStore stores the statistics of FizzBuzz queries
type StatsStore struct {
	mu    sync.Mutex
	stats map[fizzbuzz.GetFizzBuzzRequest]int
}

// statsStore is a global variable to store the stats
var statsStore = StatsStore{stats: make(map[fizzbuzz.GetFizzBuzzRequest]int)}

// Increment increments the count for a given FizzBuzz query
func (s *StatsStore) Increment(params fizzbuzz.GetFizzBuzzRequest) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stats[params]++
}

// MostFrequentQuery returns the most frequent FizzBuzz query made so far
func (s *StatsStore) MostFrequentQuery() (fizzbuzz.GetFizzBuzzRequest, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	maxCount := 0
	bestParams := fizzbuzz.GetFizzBuzzRequest{}
	for p, c := range s.stats {
		if c > maxCount {
			maxCount = c
			bestParams = p
		}
	}
	return bestParams, maxCount
}

// GetFizzBuzz returns the FizzBuzz sequence up to a given limit with custom strings for multiples of two integers
func (s *fizzbuzzSrvc) GetFizzBuzz(ctx context.Context, p *fizzbuzz.GetFizzBuzzRequest) (res []string, err error) {
	if p.Limit <= 0 || p.Int1 <= 0 || p.Int2 <= 0 {
		return nil, &fizzbuzz.TextMessage{
			Status:    400,
			Message:   "parameters must be positive integers",
			Exception: "badrequest",
		}
	}
	if p.Limit > MaxLimit {
		return nil, &fizzbuzz.TextMessage{
			Status:    400,
			Message:   "limit too large",
			Exception: "badrequest",
		}
	}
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
	statsStore.Increment(*p)
	return
}

// GetMostFrequentQuery returns the most frequent FizzBuzz query made so far
func (s *fizzbuzzSrvc) GetMostFrequentQuery(ctx context.Context) (res *fizzbuzz.GetMostFrequentQueryResponse, err error) {
	mostFrequentQuery, count := statsStore.MostFrequentQuery()
	if count == 0 {
		return nil, &fizzbuzz.TextMessage{
			Status:    204,
			Message:   "no queries made yet",
			Exception: "nocontent",
		}
	}
	return &fizzbuzz.GetMostFrequentQueryResponse{
		Int1:  mostFrequentQuery.Int1,
		Int2:  mostFrequentQuery.Int2,
		Limit: mostFrequentQuery.Limit,
		Str1:  mostFrequentQuery.Str1,
		Str2:  mostFrequentQuery.Str2,
		Count: count,
	}, nil
}
