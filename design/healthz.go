package design

import (
	. "goa.design/goa/v3/dsl"
)

// Service describes a service
var _ = Service("healthz", func() {
	Description("Health service")
	Method("GetHealthz", func() {
		Result(String)
		HTTP(func() {
			GET("/v1/healthz")
			Response(StatusOK)
		})
	})
})
