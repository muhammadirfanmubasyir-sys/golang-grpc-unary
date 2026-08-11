#!/bin/bash
export REDIS_TEST_ADDR=localhost:6379
go test -v -run "Redis" -timeout=300s ./internal/repository/
