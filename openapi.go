package openapiapi

import (
	"embed"
	"log"

	openapi "github.com/yaroune/fizz-buzz/gen/openapi"
)

// openapi service example implementation.
// The example methods log the requests and return zero values.
type openapisrvc struct {
	logger *log.Logger
}

// NewOpenapi returns the openapi service implementation.
func NewOpenapi(logger *log.Logger) openapi.Service {
	return &openapisrvc{logger}
}

var (
	//go:embed gen/http/openapi3.json
	OpenAPI3 embed.FS

	//go:embed docs
	UI embed.FS
)
