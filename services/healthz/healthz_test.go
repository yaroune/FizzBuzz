package healthz

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type Suite struct {
	suite.Suite
	testService *healthzSrvc
}

func (s *Suite) SetupSuite() {
	s.testService = &healthzSrvc{}
}

func (s *Suite) Test_GetHealthz() {
	res, err := s.testService.GetHealthz(context.Background())
	require.NoError(s.T(), err)
	require.Equal(s.T(), res, "OK!", "it should be equal to: OK!")

}
func TestSuite(t *testing.T) {
	suite.Run(t, &Suite{})
}
