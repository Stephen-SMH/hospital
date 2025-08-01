#!/bin/bash

echo "Running unit tests..."

# Run tests for all packages
go test ./controllers/... -v

echo "Tests completed!" 