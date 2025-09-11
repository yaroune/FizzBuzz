package fizzbuzz

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yaroune/fizz-buzz/gen/fizzbuzz"
	goahttp "goa.design/goa/v3/http"

	fizzbuzzSvr "github.com/yaroune/fizz-buzz/gen/http/fizzbuzz/server"
)

func TestFizzBuzz_Integration(t *testing.T) {
	svc := NewFizzBuzz()
	endpoints := fizzbuzz.NewEndpoints(svc)
	mux := goahttp.NewMuxer()
	fizzbuzzSvr.Mount(mux, fizzbuzzSvr.New(endpoints, mux, goahttp.RequestDecoder, goahttp.ResponseEncoder, nil, nil))

	ts := httptest.NewServer(mux)
	defer ts.Close()

	// Test valid request
	res, err := http.Get(ts.URL + "/v1/fizzbuzz?limit=15&int1=3&int2=5&str1=Fizz&str2=Buzz")
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", res.StatusCode)
	}

	// Test invalid request
	res, err = http.Get(ts.URL + "/v1/fizzbuzz?limit=-1&int1=3&int2=5&str1=Fizz&str2=Buzz")
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 Bad Request, got %d", res.StatusCode)
	}
}

func Test_GetMostFrequentQuery_Integration(t *testing.T) {
	svc := NewFizzBuzz()
	endpoints := fizzbuzz.NewEndpoints(svc)
	mux := goahttp.NewMuxer()
	fizzbuzzSvr.Mount(mux, fizzbuzzSvr.New(endpoints, mux, goahttp.RequestDecoder, goahttp.ResponseEncoder, nil, nil))

	ts := httptest.NewServer(mux)
	defer ts.Close()

	// Test valid request
	res, err := http.Get(ts.URL + "/v1/stats")
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", res.StatusCode)
	}

	// Test no content request
	statsStore = StatsStore{stats: make(map[fizzbuzz.GetFizzBuzzRequest]int)}
	res, err = http.Get(ts.URL + "/v1/stats")
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusNoContent {
		t.Errorf("expected 204 No Content, got %d", res.StatusCode)
	}
}
