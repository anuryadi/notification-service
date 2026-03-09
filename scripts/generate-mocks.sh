#!/bin/bash

set -e

echo "🔧 Generating mocks..."

# Check if mockgen is installed
if ! command -v mockgen &> /dev/null; then
    echo "Installing mockgen..."
    go install go.uber.org/mock/mockgen@latest
fi

# Create mocks directory if not exists
mkdir -p internal/mocks

# Generate mocks for domain interfaces
echo "Generating domain mocks..."

# User repository mock
mockgen -source=internal/domain/user.go \
    -destination=internal/mocks/mock_user_repository.go \
    -package=mocks \
    UserRepository

# User usecase mock
mockgen -source=internal/domain/user.go \
    -destination=internal/mocks/mock_user_usecase.go \
    -package=mocks \
    UserUsecase

echo "✅ Mocks generated successfully in internal/mocks/"
echo ""
echo "Generated files:"
echo "  - internal/mocks/mock_user_repository.go"
echo "  - internal/mocks/mock_user_usecase.go"
