#!/bin/bash

mkdir -p bin

LDFLAGS="-s -w"

echo "Creating Windows version..."
GOOS=windows GOARCH=amd64 go build -ldflags="$LDFLAGS" -trimpath -o bin/update-my-public-ip.exe ./cmd/updater

echo "Creating Linux version..."
GOOS=linux GOARCH=amd64 go build -ldflags="$LDFLAGS" -trimpath -o bin/update-my-public-ip ./cmd/updater

echo "Done!"
