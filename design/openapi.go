package design

import (
	. "goa.design/goa/v3/dsl"
)

var _ = Service("openapi", func() {
	Files("/openapi.json", "gen/http/openapi3.json")
	Files("/redoc", "docs/redoc.html")
	Files("/docs", "docs/swagger.html")
	Files("/swagger-ui-bundle.js", "docs/swagger-ui-bundle.js")
	Files("/swagger-ui.css", "docs/swagger-ui.css")
	Meta("swagger:generate", "false")
})
