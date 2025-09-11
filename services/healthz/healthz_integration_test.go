package healthz

import (
	"net/http"
	"net/http/httptest"
	"testing"

	goahttp "goa.design/goa/v3/http"

	"github.com/yaroune/fizz-buzz/gen/healthz"
	healthzSvr "github.com/yaroune/fizz-buzz/gen/http/healthz/server"
)

func TestGetHealthz_Integration(t *testing.T) {
	svc := NewHealthz()
	endpoints := healthz.NewEndpoints(svc)
	mux := goahttp.NewMuxer()
	healthzSvr.Mount(mux, healthzSvr.New(endpoints, mux, goahttp.RequestDecoder, goahttp.ResponseEncoder, nil, nil))

	ts := httptest.NewServer(mux)
	defer ts.Close()

	res, err := http.Get(ts.URL + "/v1/healthz")
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", res.StatusCode)
	}
}
