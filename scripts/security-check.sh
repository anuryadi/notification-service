#!/bin/bash

set -e

echo "🔒 Running security checks..."

# Check if gosec is installed
if ! command -v gosec &> /dev/null; then
    echo "Installing gosec..."
    go install github.com/securego/gosec/v2/cmd/gosec@latest
fi

# Run gosec
echo "Running gosec..."
gosec -fmt=json -out=gosec-report.json ./...

# Check for common issues
echo ""
echo "Checking for common security issues..."

# Check for hardcoded secrets
echo "Checking for hardcoded secrets..."
if grep -r "password.*=.*\"" --include="*.go" .; then
    echo "⚠️  Warning: Possible hardcoded passwords found"
fi

# Check for TODO/FIXME security comments
echo "Checking for security TODOs..."
if grep -r "TODO.*security\|FIXME.*security" --include="*.go" .; then
    echo "⚠️  Warning: Security TODOs found"
fi

# Check .env file
if [ -f .env ]; then
    echo "Checking .env file..."
    
    if grep -q "JWT_SECRET=your-secret-key" .env; then
        echo "❌ Error: Default JWT_SECRET detected in .env"
        exit 1
    fi
    
    if grep -q "DB_PASSWORD=postgres" .env; then
        echo "⚠️  Warning: Default database password detected"
    fi
fi

echo ""
echo "✅ Security check completed!"
echo "Review gosec-report.json for detailed findings"
