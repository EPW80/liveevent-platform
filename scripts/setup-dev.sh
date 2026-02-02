#!/bin/bash

# Setup Development Environment Script
echo "Setting up LiveEvent Platform development environment..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "Error: Go is not installed. Please install Go 1.21 or higher."
    exit 1
fi

echo "Go version: $(go version)"

# Create .env files from examples
echo "Creating .env files from examples..."
for service in api-gateway ticketing user payment notification analytics; do
    if [ ! -f "services/$service/.env" ]; then
        cp "services/$service/.env.example" "services/$service/.env"
        echo "Created .env for $service"
    else
        echo ".env already exists for $service, skipping..."
    fi
done

# Install dependencies
echo "Installing Go dependencies..."
make deps

# Create bin directory
mkdir -p bin

echo ""
echo "Development environment setup complete!"
echo ""
echo "Next steps:"
echo "1. Update .env files in each service directory with your configuration"
echo "2. Start required infrastructure (MongoDB, Redis, etc.)"
echo "3. Run 'make run-all' to start all services"
echo ""
