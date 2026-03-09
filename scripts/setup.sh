#!/bin/bash

set -e

echo "🚀 Setting up Go Boilerplate..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21 or higher."
    exit 1
fi

echo "✅ Go is installed: $(go version)"

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "⚠️  Docker is not installed. You'll need Docker to run PostgreSQL and Redis."
else
    echo "✅ Docker is installed: $(docker --version)"
fi

# Copy .env.example to .env if not exists
if [ ! -f .env ]; then
    echo "📝 Creating .env file..."
    cp .env.example .env
    echo "✅ .env file created. Please update with your configuration."
else
    echo "✅ .env file already exists"
fi

# Install Go dependencies
echo "📦 Installing Go dependencies..."
go mod download
echo "✅ Dependencies installed"

# Install development tools
echo "🔧 Installing development tools..."

# Install swag for Swagger
if ! command -v swag &> /dev/null; then
    echo "Installing swag..."
    go install github.com/swaggo/swag/cmd/swag@latest
fi

# Install golangci-lint
if ! command -v golangci-lint &> /dev/null; then
    echo "Installing golangci-lint..."
    go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
fi

# Install mockgen
if ! command -v mockgen &> /dev/null; then
    echo "Installing mockgen..."
    go install go.uber.org/mock/mockgen@latest
fi

echo "✅ Development tools installed"

# Generate Swagger docs
echo "📚 Generating Swagger documentation..."
swag init -g cmd/api/main.go -o docs
echo "✅ Swagger docs generated"

# Generate mocks
echo "🔧 Generating mocks..."
chmod +x scripts/generate-mocks.sh
./scripts/generate-mocks.sh
echo "✅ Mocks generated"

# Create necessary directories
echo "📁 Creating directories..."
mkdir -p uploads
mkdir -p bin
echo "✅ Directories created"

echo ""
echo "✨ Setup complete!"
echo ""
echo "Next steps:"
echo "1. Update .env with your configuration"
echo "2. Start PostgreSQL and Redis: docker-compose up -d postgres redis"
echo "3. Run migrations: make migrate-up"
echo "4. Start the application: make run"
echo ""
echo "Development commands:"
echo "  make mocks          - Generate mocks for testing"
echo "  make test           - Run tests"
echo "  make lint           - Run linters"
echo "  make security-check - Run security checks"
echo ""
echo "For more information, see README.md"
