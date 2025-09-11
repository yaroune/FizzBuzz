package design

import (
	. "goa.design/goa/v3/dsl"
)

// Service describes a service
var _ = Service("fizzbuzz", func() {
	Description("Fizzbuzz service")
	Error("badrequest", TextMessage, "Bad Request")
	Error("internalservererror", TextMessage, "Internal Server Error")
	Error("notfound", TextMessage, "Not Found")
	Error("forbidden", TextMessage, "Forbidden")
	Error("nocontent", TextMessage, "No content")
	Method("GetFizzBuzz", func() {
		Description("Returns the FizzBuzz sequence up to a given limit with custom strings for multiples of two integers")
		Payload(GetFizzBuzzRequest)
		Result(GetFizzBuzzResponse)
		HTTP(func() {
			GET("/v1/fizzbuzz")
			Params(func() {
				Param("int1", Int, "First integer", func() {
					Example(3)
				})
				Param("int2", Int, "Second integer", func() {
					Example(5)
				})
				Param("limit", Int, "Limit", func() {
					Example(100)
				})
				Param("str1", String, "First string", func() {
					Example("Fizz")
				})
				Param("str2", String, "Second string", func() {
					Example("Buzz")
				})
			})
			Response(StatusOK)
			Response("badrequest", StatusBadRequest)
			Response("internalservererror", StatusInternalServerError)
			Response("notfound", StatusNotFound)
			Response("forbidden", StatusForbidden)
			Response("nocontent", StatusNoContent)
		})
	})
	Method("GetMostFrequentQuery", func() {
		Description("Returns the most frequent FizzBuzz query made so far")
		Result(GetMostFrequentQueryResponse)
		HTTP(func() {
			GET("/v1/stats")
			Response(StatusOK)
			Response("badrequest", StatusBadRequest)
			Response("internalservererror", StatusInternalServerError)
			Response("notfound", StatusNotFound)
			Response("forbidden", StatusForbidden)
			Response("nocontent", StatusNoContent)
		})
	})
})

var GetFizzBuzzRequest = Type("GetFizzBuzzRequest", func() {
	Description("FizzBuzz request payload")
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

var GetMostFrequentQueryResponse = Type("GetMostFrequentQueryResponse", func() {
	Description("Most frequent FizzBuzz query response payload")
	Attribute("int1", Int, "First integer")
	Attribute("int2", Int, "Second integer")
	Attribute("limit", Int, "Limit")
	Attribute("str1", String, "First string")
	Attribute("str2", String, "Second string")
	Attribute("count", Int, "Number of times this query was made")
	Required("int1", "int2", "limit", "str1", "str2", "count")
	Example("sample", func() {
		Value(Val{
			"int1":  3,
			"int2":  5,
			"limit": 100,
			"str1":  "Fizz",
			"str2":  "Buzz",
			"count": 10,
		})
	})
})
