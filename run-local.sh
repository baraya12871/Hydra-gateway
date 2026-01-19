#!/bin/bash
# run-local.sh
export PORT=8099
CGO_ENABLED=0 go run cmd/server/main.go
