#!/bin/bash

set -e

echo "Running tests..."

# Run tests with coverage
go test -v -race -coverprofile=coverage.out -covermode=atomic ./...

# Display coverage
go tool cover -func=coverage.out

# Generate HTML coverage report
go tool cover -html=coverage.out -o coverage.html

echo "Coverage report generated: coverage.html"
