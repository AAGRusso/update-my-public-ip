#!/bin/bash

DEST=../bin
mkdir -p $DEST

LDFLAGS="-s -w"

echo "Creating Windows version..."
GOOS=windows GOARCH=amd64 go build -ldflags="$LDFLAGS" -trimpath -o $DEST/update-my-public-ip.exe ../cmd/updater

echo "Creating Linux version..."
GOOS=linux GOARCH=amd64 go build -ldflags="$LDFLAGS" -trimpath -o $DEST/update-my-public-ip ../cmd/updater

echo "Done!"
