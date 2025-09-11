package fizzbuzz

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/yaroune/fizz-buzz/gen/fizzbuzz"
)

type Suite struct {
	suite.Suite
	testService *fizzbuzzSrvc
}

func (s *Suite) SetupSuite() {
	s.testService = &fizzbuzzSrvc{}
}

func (s *Suite) Test_GetFizzBuzz() {
	var (
		input = &fizzbuzz.GetFizzBuzzRequest{
			Int1:  3,
			Int2:  5,
			Limit: 30,
			Str1:  "Fizz",
			Str2:  "Buzz",
		}
		output = []struct {
			input int
			want  string
		}{
			{1, "1"},
			{2, "2"},
			{3, "Fizz"},
			{4, "4"},
			{5, "Buzz"},
			{6, "Fizz"},
			{7, "7"},
			{8, "8"},
			{9, "Fizz"},
			{10, "Buzz"},
			{11, "11"},
			{12, "Fizz"},
			{13, "13"},
			{14, "14"},
			{15, "FizzBuzz"},
			{16, "16"},
			{17, "17"},
			{18, "Fizz"},
			{19, "19"},
			{20, "Buzz"},
			{21, "Fizz"},
			{22, "22"},
			{23, "23"},
			{24, "Fizz"},
			{25, "Buzz"},
			{26, "26"},
			{27, "Fizz"},
			{28, "28"},
			{29, "29"},
			{30, "FizzBuzz"},
		}
	)
	res, err := s.testService.GetFizzBuzz(context.Background(), input)
	require.NoError(s.T(), err)
	for i, v := range res {
		require.Equal(s.T(), v, output[i].want, "they should be equal")
	}
}
func (s *Suite) Test_GetFizzBuzz_InvalidParameters() {
	var (
		inputs = []*fizzbuzz.GetFizzBuzzRequest{
			{Int1: -3, Int2: 5, Limit: 30, Str1: "Fizz", Str2: "Buzz"},
			{Int1: 3, Int2: -5, Limit: 30, Str1: "Fizz", Str2: "Buzz"},
			{Int1: 3, Int2: 5, Limit: -30, Str1: "Fizz", Str2: "Buzz"},
			{Int1: 0, Int2: 5, Limit: 30, Str1: "Fizz", Str2: "Buzz"},
			{Int1: 3, Int2: 0, Limit: 30, Str1: "Fizz", Str2: "Buzz"},
			{Int1: 3, Int2: 5, Limit: 0, Str1: "	Fizz", Str2: "Buzz"},
			{Int1: 3, Int2: 5, Limit: MaxLimit + 1, Str1: "Fizz", Str2: "Buzz"},
		}
	)
	for _, input := range inputs {
		_, err := s.testService.GetFizzBuzz(context.Background(), input)
		require.Error(s.T(), err)
		require.IsType(s.T(), &fizzbuzz.TextMessage{}, err)
		errMsg := err.(*fizzbuzz.TextMessage)
		require.Equal(s.T(), 400, errMsg.Status)
		require.Equal(s.T(), "badrequest", errMsg.Exception)
	}
}

func (s *Suite) Test_GetMostFrequentQuery() {
	statsStore = StatsStore{stats: make(map[fizzbuzz.GetFizzBuzzRequest]int)}
	var (
		inputs = []*fizzbuzz.GetFizzBuzzRequest{
			{Int1: 3, Int2: 5, Limit: 30, Str1: "Fizz", Str2: "Buzz"},
			{Int1: 3, Int2: 5, Limit: 30, Str1: "Fizz", Str2: "Buzz"},
			{Int1: 2, Int2: 4, Limit: 20, Str1: "Foo", Str2: "Bar"},
			{Int1: 3, Int2: 5, Limit: 30, Str1: "Fizz", Str2: "Buzz"},
			{Int1: 2, Int2: 4, Limit: 20, Str1: "Foo", Str2: "Bar"},
			{Int1: 6, Int2: 9, Limit: 60, Str1: "Baz", Str2: "Qux"},
		}
	)
	// Make the queries
	for _, input := range inputs {
		_, err := s.testService.GetFizzBuzz(context.Background(), input)
		require.NoError(s.T(), err)
	}
	// Get the most frequent query
	res, err := s.testService.GetMostFrequentQuery(context.Background())
	require.NoError(s.T(), err)
	require.Equal(s.T(), 3, res.Count)
	require.Equal(s.T(), 3, res.Int1)
	require.Equal(s.T(), 5, res.Int2)
	require.Equal(s.T(), 30, res.Limit)
	require.Equal(s.T(), "Fizz", res.Str1)
	require.Equal(s.T(), "Buzz", res.Str2)
}

func (s *Suite) Test_GetMostFrequentQuery_NoQueries() {
	statsStore = StatsStore{stats: make(map[fizzbuzz.GetFizzBuzzRequest]int)}
	_, err := s.testService.GetMostFrequentQuery(context.Background())
	require.Error(s.T(), err)
	require.IsType(s.T(), &fizzbuzz.TextMessage{}, err)
	errMsg := err.(*fizzbuzz.TextMessage)
	require.Equal(s.T(), 204, errMsg.Status)
	require.Equal(s.T(), "nocontent", errMsg.Exception)
}

func TestSuite(t *testing.T) {
	suite.Run(t, &Suite{})
}
