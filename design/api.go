package design

import (
	. "goa.design/goa/v3/dsl"
)

var _ = API("api", func() {
	Title("Fizz-Buzz API")
	Description("API that handle Fizz-Buzz application resources")
	Version("1.0")
	Server("api", func() {
		Description("api hosts the API Service.")
		Host("localhost", func() {
			URI("http://localhost:8080")
		})
	})
})
