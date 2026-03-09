#!/bin/bash

set -e

echo "🔍 Running SonarQube analysis..."

# Check if sonar-scanner is installed
if ! command -v sonar-scanner &> /dev/null; then
    echo "❌ sonar-scanner not found!"
    echo ""
    echo "Install sonar-scanner:"
    echo "  macOS: brew install sonar-scanner"
    echo "  Linux: Download from https://docs.sonarqube.org/latest/analysis/scan/sonarscanner/"
    exit 1
fi

# Generate test coverage
echo "📊 Generating test coverage..."
go test -coverprofile=coverage.out -covermode=atomic ./...

# Generate test report in JSON format
echo "📝 Generating test report..."
go test -json ./... > test-report.json 2>&1 || true

# Run golangci-lint with checkstyle format for SonarQube
echo "🔧 Running golangci-lint..."
golangci-lint run --out-format checkstyle > golangci-lint-report.xml 2>&1 || true

# Run SonarQube scanner
echo "🚀 Running SonarQube scanner..."
sonar-scanner

echo "✅ SonarQube analysis completed!"
echo ""
echo "View results at your SonarQube server"
