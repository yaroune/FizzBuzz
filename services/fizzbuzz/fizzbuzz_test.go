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
func TestSuite(t *testing.T) {
	suite.Run(t, &Suite{})
}
