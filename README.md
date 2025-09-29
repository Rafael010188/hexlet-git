# Go Web Server with Middleware

A lightweight Go web server built with the Fiber framework, featuring request ID tracking, logging, and rate limiting middleware.

## Features

- **HTTP Endpoints**: Multiple REST endpoints (`/`, `/foo`, `/bar`)
- **Request ID Middleware**: Automatic UUID generation for request tracking
- **Logging Middleware**: Structured logging with request IDs using Logrus
- **Rate Limiting**: IP-based rate limiting (1 request per 2 seconds)
- **Comprehensive Testing**: Full test suite with table-driven tests
- **Automated Testing**: Shell script for end-to-end testing

## Tech Stack

- **Go** - Programming language
- **Fiber v2** - Web framework
- **Logrus** - Structured logging
- **testify/require** - Testing assertions

## Project Structure

```
├── 32.go              # Main web server application
├── 32_test.go         # Comprehensive test suite
├── test_server.sh     # Automated testing script
├── go.mod             # Go module definition
├── go.sum             # Go module checksums
├── .gitignore         # Git ignore rules
├── PEOPLE.md          # Contributors list
└── README.md          # This file
```

## Getting Started

### Prerequisites

- Go 1.25.1 or higher
- curl (for testing)

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd hexlet-git
```

2. Install dependencies:
```bash
go mod download
```

### Running the Server

Start the web server:
```bash
go run 32.go
```

The server will start on `http://localhost:8080`

### Available Endpoints

- `GET /` - Root endpoint (no middleware applied)
- `GET /foo` - Foo endpoint with full middleware stack
- `GET /bar` - Bar endpoint with full middleware stack

### Testing

#### Run Unit Tests
```bash
go test -v
```

#### Run with Coverage
```bash
go test -v -cover
```

#### cURL Examples
```bash
./test_server.sh
```

The script will:
1. Start the server
2. Make multiple curl requests to test endpoints
3. Demonstrate rate limiting behavior
4. Stop the server and display results

### Middleware Details

#### Request ID Middleware
- Generates unique UUID for each request
- Adds `X-Request-Id` header to responses
- Available in request context for logging

#### Logging Middleware
- Logs all requests in format: `{request-id} {method} {path} - {status}`
- Writes to `.log` file
- Integrates with request ID middleware

#### Rate Limiting Middleware
- Limits requests per IP address
- Configuration: 1 request per 2 seconds
- Returns HTTP 429 (Too Many Requests) when limit exceeded
- Uses IP address as key generator

### Architecture Notes

- **Middleware Order**: Request ID → Logger → Rate Limiter → Handler
- **Root Endpoint Special Case**: Defined before middleware, so bypasses all middleware
- **Error Handling**: Graceful handling of rate limiting and 404 errors
- **Testing Strategy**: Table-driven tests with isolated app instances

## Development

### Running Tests in Watch Mode
```bash
# Install a file watcher like entr
find . -name "*.go" | entr -r go test -v
```

### Debugging
The server logs all requests to `.log` file with request IDs for easy debugging.

## Contributing

See [PEOPLE.md](PEOPLE.md) for the list of contributors.

## License

This project is part of a Hexlet Git learning exercise.
