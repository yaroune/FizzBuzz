package design

import (
	. "goa.design/goa/v3/dsl"
)

// Service describes a service
var _ = Service("fizzbuzz", func() {
	Description("Health service")
	Method("GetFizzBuzz", func() {
		Payload(GetFizzBuzzRequest)
		Result(GetFizzBuzzResponse)
		HTTP(func() {
			GET("/v1/fizzbuzz")
			Param("int1")
			Param("int2")
			Param("limit")
			Param("str1")
			Param("str2")
			Response(StatusOK)
		})
	})
})

var GetFizzBuzzRequest = Type("GetFizzBuzzRequest", func() {
	Attribute("int1", Int, "First integer")
	Attribute("int2", Int, "Second integer")
	Attribute("limit", Int, "Limit")
	Attribute("str1", String, "First string")
	Attribute("str2", String, "Second string")
	Required("int1", "int2", "limit", "str1", "str2")
	Example("sample", func() {
		Value(Val{
			"int1":  3,
			"int2":  5,
			"limit": 100,
			"str1":  "Fizz",
			"str2":  "Buzz",
		})
	})
})

var GetFizzBuzzResponse = ArrayOf(String)
