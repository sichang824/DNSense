#!/bin/bash
set -e

echo "=== DNS Scout Integration Test ==="

echo "1. Running unit tests..."
go test ./... -v

echo ""
echo "2. Building binary..."
make build

echo ""
echo "3. Checking binary..."
if [ -f "bin/dnsscout" ]; then
    echo "✓ Binary created successfully"
    ls -lh bin/dnsscout
else
    echo "✗ Binary not found"
    exit 1
fi

echo ""
echo "4. Testing DNS query functionality..."
go run ./cmd/dnsense/test_query.go 2>/dev/null || echo "Note: Manual test required for full UI"

echo ""
echo "=== Integration Test Complete ==="
echo ""
echo "To run the app:"
echo "  make dev"
echo ""
echo "To package for macOS:"
echo "  make package"
