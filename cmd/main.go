package main

import (
	"log"
	"net/http"

	goahttp "goa.design/goa/v3/http"

	fizzbuzzSvr "github.com/yaroune/fizz-buzz/gen/http/fizzbuzz/server"
	healthzSvr "github.com/yaroune/fizz-buzz/gen/http/healthz/server"

	fizzbuzzGen "github.com/yaroune/fizz-buzz/gen/fizzbuzz"
	healthzGen "github.com/yaroune/fizz-buzz/gen/healthz"
	fizzbuzzApi "github.com/yaroune/fizz-buzz/services/fizzbuzz"
	healthzApi "github.com/yaroune/fizz-buzz/services/healthz"
)

func main() {
	// Instantiate the service
	var (
		healthzSvc  healthzGen.Service
		fizzbuzzSvc fizzbuzzGen.Service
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

	// Mount the handler on the mux
	healthzSvr.Mount(mux, healthzHandler)
	fizzbuzzSvr.Mount(mux, fizzbuzzHandler)

	// Create a new HTTP server
	port := "8080"
	server := &http.Server{Addr: ":" + port, Handler: mux}

	// Log the supported routes
	for _, mount := range healthzHandler.Mounts {
		log.Printf("%q mounted on %s %s", mount.Method, mount.Verb, mount.Pattern)
	}
	for _, mount := range fizzbuzzHandler.Mounts {
		log.Printf("%q mounted on %s %s", mount.Method, mount.Verb, mount.Pattern)
	}

	// Start the server (this will block the execution)
	log.Printf("Starting fizz-buzz service on :%s", port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
