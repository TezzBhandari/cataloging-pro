FROM golang:1.26.3-alpine3.23 AS builder
WORKDIR /app

# Copy the go source
COPY cmd/main.go cmd/main.go
COPY internal/ internal/
COPY docs/ docs/
COPY pkg/ pkg/

# Copy the Go Modules manifests
COPY go.mod go.mod
COPY go.sum go.sum
COPY vendor/ vendor/

RUN go build -ldflags="-w -s" -trimpath -o server cmd/main.go

# runtime stage 
FROM alpine:3.23

WORKDIR /app
COPY --from=builder /app/server  /app/server .

USER 65532:65532

ENTRYPOINT ["/app/server"]
