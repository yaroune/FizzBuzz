package main

import (
	"context"
	"fmt"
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
	fmt.Println("APP_ENV:", os.Getenv("APP_ENV"))
	if os.Getenv("APP_ENV") == "development" {
		fmt.Println("APP_ENV:", os.Getenv("APP_ENV"))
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
	// Configure the server
	// Get the port from the environment or default to 8080
	port := os.Getenv("APP_PORT")
	if port == "" {
		if os.Getenv("APP_ENV") == "production" {
			port = "8443" // HTTPS
		} else {
			port = "8080" // HTTP
		}
	}
	// Create a new HTTP server
	server := &http.Server{Addr: ":" + port, Handler: handler}

	// Log the supported routes
	for _, mount := range healthzHandler.Mounts {
		logger.Infof("%q mounted on %s %s", mount.Method, mount.Verb, mount.Pattern)
	}
	for _, mount := range fizzbuzzHandler.Mounts {
		logger.Infof("%q mounted on %s %s", mount.Method, mount.Verb, mount.Pattern)
	}

	if os.Getenv("APP_ENV") == "production" {
		certFile := os.Getenv("TLS_CERT_PATH")
		keyFile := os.Getenv("TLS_KEY_PATH")
		logger.Infof("Starting fizz-buzz service on :%s with TLS", port)
		// Start the server (this will block the execution)
		if err := server.ListenAndServeTLS(certFile, keyFile); err != nil {
			logger.Fatal(err)
		}
	} else {
		// Start the server (this will block the execution)
		logger.Infof("Starting fizz-buzz service on :%s", port)
		if err := server.ListenAndServe(); err != nil {
			logger.Fatal(err)
		}
	}
}
