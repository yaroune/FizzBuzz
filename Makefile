.PHONY: goa
goa:
	go install goa.design/goa/v3/cmd/goa@v3.21.1

.PHONY: gen
gen: goa
	go install goa.design/goa/v3/cmd/goa@v3.21.1
	goa gen github.com/yaroune/fizz-buzz/design 

.PHONY: test
test:
	go test ./... -v

.PHONY: run
run:
	go run ./cmd