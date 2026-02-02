#!/bin/bash

# Install Development Tools Script
echo "Installing development tools..."

# Install golangci-lint
if ! command -v golangci-lint &> /dev/null; then
    echo "Installing golangci-lint..."
    go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
else
    echo "golangci-lint already installed"
fi

# Install air (live reload)
if ! command -v air &> /dev/null; then
    echo "Installing air for live reload..."
    go install github.com/cosmtrek/air@latest
else
    echo "air already installed"
fi

# Install go-migrate
if ! command -v migrate &> /dev/null; then
    echo "Installing go-migrate..."
    go install -tags 'mongodb' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
else
    echo "migrate already installed"
fi

echo ""
echo "Tools installed successfully!"
echo "Make sure \$GOPATH/bin is in your PATH"
