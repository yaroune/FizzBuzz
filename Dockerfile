# Step 1: Build 
FROM golang:1.24-alpine AS builder

WORKDIR /src
RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o fizz-buzz ./cmd/

# Step 2: Secure final image
FROM alpine:latest

RUN apk update && \
    apk upgrade --available && \
    rm -rf /var/cache/apk/* && \
    addgroup -g 666 -S fizz-buzz && \
    adduser -g fizz-buzz -s /bin/sh -G fizz-buzz -SD -u 666 fizz-buzz

WORKDIR /app/

COPY --from=builder /src/fizz-buzz /app/fizz-buzz
COPY --chmod=755 docs/ docs/
COPY --chmod=755 gen/http/openapi3.json gen/http/openapi3.json

USER fizz-buzz:fizz-buzz

EXPOSE 8080/tcp

ENTRYPOINT ["/app/fizz-buzz"]
