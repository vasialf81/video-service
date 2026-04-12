#!/bin/bash

protoc --go_out=./internals/api/grpc --go-grpc_out=./internals/api/grpc ./internals/api/grpc/proto/*.proto