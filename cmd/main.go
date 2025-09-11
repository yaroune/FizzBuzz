package main

import (
	"context"
	"net/http"
	"os"

	goahttp "goa.design/goa/v3/http"

	fizzbuzzSvr "github.com/yaroune/fizz-buzz/gen/http/fizzbuzz/server"
	healthzSvr "github.com/yaroune/fizz-buzz/gen/http/healthz/server"
	openapiSvr "github.com/yaroune/fizz-buzz/gen/http/openapi/server"

	fizzbuzzGen "github.com/yaroune/fizz-buzz/gen/fizzbuzz"
	healthzGen "github.com/yaroune/fizz-buzz/gen/healthz"
	fizzbuzzApi "github.com/yaroune/fizz-buzz/services/fizzbuzz"
	healthzApi "github.com/yaroune/fizz-buzz/services/healthz"
)

func main() {
	logger := NewCustomLogger()
	// Instantiate the service
	var (
		healthzSvc  healthzGen.Service
		fizzbuzzSvc fizzbuzzGen.Service
		// openapiSvc  openapiGen.Service
	)
	{
		healthzSvc = healthzApi.NewHealthz()
		fizzbuzzSvc = fizzbuzzApi.NewFizzBuzz()
	}

	// Wrap it in the generated endpoints

	healthzEndpoints := healthzGen.NewEndpoints(healthzSvc)
	fizzbuzzEndpoints := fizzbuzzGen.NewEndpoints(fizzbuzzSvc)

	// Build an HTTP handler
	mux := goahttp.NewMuxer()
	requestDecoder := goahttp.RequestDecoder
	responseEncoder := goahttp.ResponseEncoder
	healthzHandler := healthzSvr.New(healthzEndpoints, mux, requestDecoder, responseEncoder, nil, nil)
	fizzbuzzHandler := fizzbuzzSvr.New(fizzbuzzEndpoints, mux, requestDecoder, responseEncoder, nil, nil)
	if os.Getenv("SHOW_API_DOCS") == "true" {
		eh := func(ctx context.Context, w http.ResponseWriter, err error) {}
		openapiServer := openapiSvr.New(nil, mux, requestDecoder, responseEncoder, eh, nil, nil, nil, nil, nil, nil)
		openapiServer.Mount(mux)
		logger.Info("API documentation available at http://localhost:8080/redoc and http://localhost:8080/docs")
	}

	// Mount the handler on the mux
	healthzSvr.Mount(mux, healthzHandler)
	fizzbuzzSvr.Mount(mux, fizzbuzzHandler)

	var handler http.Handler = mux
	handler = Log(logger, mux)
	// Create a new HTTP server
	port := "8080"
	server := &http.Server{Addr: ":" + port, Handler: handler}

	// Log the supported routes
	for _, mount := range healthzHandler.Mounts {
		logger.Infof("%q mounted on %s %s", mount.Method, mount.Verb, mount.Pattern)
	}
	for _, mount := range fizzbuzzHandler.Mounts {
		logger.Infof("%q mounted on %s %s", mount.Method, mount.Verb, mount.Pattern)
	}

	// Start the server (this will block the execution)
	logger.Infof("Starting fizz-buzz service on :%s", port)
	if err := server.ListenAndServe(); err != nil {
		logger.Fatal(err)
	}
}
