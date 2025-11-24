#!/bin/bash
# Setup script for WriteWithMe

echo "Setting up WriteWithMe..."

# Create logs directory if it doesn't exist
if [ ! -d "logs" ]; then
    echo "Creating logs directory..."
    mkdir -p logs
fi

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "Error: Go is not installed. Please install Go 1.25 or higher."
    exit 1
fi

echo "Go version:"
go version

# Download dependencies
echo "Downloading Go dependencies..."
go mod download

echo ""
echo "Setup complete!"
echo ""
echo "To run the application:"
echo "  go run cmd/main.go"
echo ""
echo "The application will be available at:"
echo "  http://localhost:8080/writewithme/api/v1/"
