#!/bin/bash 

# linter
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.11.4

# grpc
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# hot reload tool
go install github.com/air-verse/air@latest
# debugger tool
go install github.com/go-delve/delve/cmd/dlv@latest