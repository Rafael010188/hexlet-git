#!/bin/bash

# Simple test script: start server, make curl requests, stop server

set -e

echo "" > .log

echo "Starting server..."
go run 32.go &
SERVER_PID=$!

# Wait for server to start
sleep 3

echo "Making curl requests..."

curl http://localhost:8080/
echo

curl http://localhost:8080/foo
echo

curl http://localhost:8080/bar
echo

curl http://localhost:8080/nonexistent
echo

curl -X POST http://localhost:8080/foo
echo

echo "Stopping server..."


kill $SERVER_PID
lsof -ti:8080 | xargs kill -9

echo "Server log:"
cat .log

echo "Done."
