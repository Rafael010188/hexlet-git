package main

import (
	"bytes"
	"io"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/stretchr/testify/require"
)

// createTestApp creates a Fiber app similar to the main function but for testing
func createTestApp(logOutput io.Writer) *fiber.App {
	webApp := fiber.New(fiber.Config{
		ReadBufferSize: 16 * 1024,
	})

	// First define the root route (matches original structure)
	webApp.Get("/", func(c *fiber.Ctx) error {
		return c.SendStatus(200)
	})

	// Then apply middlewares (matches original structure)
	webApp.Use(requestid.New())

	webApp.Use(logger.New(logger.Config{
		Format: "${locals:requestid} ${method} ${path} - ${status}\n",
		Output: logOutput,
	}))

	webApp.Use(limiter.New(limiter.Config{
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		Max:        1,
		Expiration: 2 * time.Second,
	}))

	// Then define other routes
	webApp.Get("/foo", func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	webApp.Get("/bar", func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	return webApp
}

// createTestAppWithoutRateLimit creates a Fiber app for testing without rate limiting
func createTestAppWithoutRateLimit(logOutput io.Writer) *fiber.App {
	webApp := fiber.New(fiber.Config{
		ReadBufferSize: 16 * 1024,
	})

	// Apply middlewares first
	webApp.Use(requestid.New())

	webApp.Use(logger.New(logger.Config{
		Format: "${locals:requestid} ${method} ${path} - ${status}\n",
		Output: logOutput,
	}))

	// Then define routes (this matches the original structure where root is defined first)
	webApp.Get("/", func(c *fiber.Ctx) error {
		return c.SendStatus(200)
	})

	webApp.Get("/foo", func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	webApp.Get("/bar", func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	return webApp
}

func TestEndpoints(t *testing.T) {
	logBuffer := &bytes.Buffer{}
	app := createTestAppWithoutRateLimit(logBuffer)

	testCases := []struct {
		name           string
		method         string
		path           string
		expectedStatus int
		description    string
	}{
		{
			name:           "root_endpoint",
			method:         "GET",
			path:           "/",
			expectedStatus: 200,
			description:    "Root endpoint should return 200",
		},
		{
			name:           "foo_endpoint",
			method:         "GET",
			path:           "/foo",
			expectedStatus: 200,
			description:    "Foo endpoint should return 200",
		},
		{
			name:           "bar_endpoint",
			method:         "GET",
			path:           "/bar",
			expectedStatus: 200,
			description:    "Bar endpoint should return 200",
		},
		{
			name:           "nonexistent_endpoint",
			method:         "GET",
			path:           "/nonexistent",
			expectedStatus: 404,
			description:    "Nonexistent endpoint should return 404",
		},
		{
			name:           "post_to_foo",
			method:         "POST",
			path:           "/foo",
			expectedStatus: 405,
			description:    "POST to foo endpoint should return 405 Method Not Allowed",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			resp, err := app.Test(req)
			require.NoError(t, err, tc.description)
			require.Equal(t, tc.expectedStatus, resp.StatusCode, tc.description)
		})
	}
}

func TestRequestIDMiddleware(t *testing.T) {
	logBuffer := &bytes.Buffer{}
	app := createTestAppWithoutRateLimit(logBuffer)

	testCases := []struct {
		name        string
		path        string
		description string
	}{
		{
			name:        "request_id_on_foo",
			path:        "/foo",
			description: "Request ID should be added to foo endpoint",
		},
		{
			name:        "request_id_on_bar",
			path:        "/bar",
			description: "Request ID should be added to bar endpoint",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tc.path, nil)
			resp, err := app.Test(req)
			require.NoError(t, err, tc.description)

			// Check that X-Request-Id header is present in response (note: lowercase 'd' in 'Id')
			requestID := resp.Header.Get("X-Request-Id")
			require.NotEmpty(t, requestID, "Request ID should be present in response header")
			require.Len(t, requestID, 36, "Request ID should be a UUID (36 characters)")
		})
	}
}

func TestLoggingMiddleware(t *testing.T) {
	testCases := []struct {
		name           string
		method         string
		path           string
		expectedStatus int
		shouldContain  []string
		description    string
	}{
		{
			name:           "log_get_foo",
			method:         "GET",
			path:           "/foo",
			expectedStatus: 200,
			shouldContain:  []string{"GET", "/foo", "200"},
			description:    "Should log GET request to foo with status 200",
		},
		{
			name:           "log_get_bar",
			method:         "GET",
			path:           "/bar",
			expectedStatus: 200,
			shouldContain:  []string{"GET", "/bar", "200"},
			description:    "Should log GET request to bar with status 200",
		},
		{
			name:           "log_not_found",
			method:         "GET",
			path:           "/notfound",
			expectedStatus: 404,
			shouldContain:  []string{"GET", "/notfound", "404"},
			description:    "Should log GET request to nonexistent path with status 404",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			logBuffer := &bytes.Buffer{}
			app := createTestApp(logBuffer)

			req := httptest.NewRequest(tc.method, tc.path, nil)
			resp, err := app.Test(req)
			require.NoError(t, err, tc.description)
			require.Equal(t, tc.expectedStatus, resp.StatusCode, tc.description)

			logOutput := logBuffer.String()
			require.NotEmpty(t, logOutput, "Log output should not be empty")

			// Check that all expected strings are present in the log
			for _, expected := range tc.shouldContain {
				require.Contains(t, logOutput, expected, "Log should contain: "+expected)
			}

			// Check that request ID is logged (UUID format)
			lines := strings.Split(strings.TrimSpace(logOutput), "\n")
			require.Greater(t, len(lines), 0, "Should have at least one log line")

			lastLogLine := lines[len(lines)-1]
			parts := strings.Fields(lastLogLine)
			require.Greater(t, len(parts), 0, "Log line should have parts")

			// First part should be the request ID (UUID format)
			requestID := parts[0]
			require.Len(t, requestID, 36, "Request ID in log should be 36 characters (UUID format)")
		})
	}
}

func TestRateLimitingMiddleware(t *testing.T) {
	testCases := []struct {
		name           string
		path           string
		requestCount   int
		expectedFirst  int
		expectedSecond int
		description    string
	}{
		{
			name:           "rate_limit_foo",
			path:           "/foo",
			requestCount:   2,
			expectedFirst:  200,
			expectedSecond: 429,
			description:    "Should rate limit requests to /foo (1 req per 2 seconds)",
		},
		{
			name:           "rate_limit_bar",
			path:           "/bar",
			requestCount:   2,
			expectedFirst:  200,
			expectedSecond: 429,
			description:    "Should rate limit requests to /bar (1 req per 2 seconds)",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create a fresh app instance for each test case to avoid rate limiter state interference
			logBuffer := &bytes.Buffer{}
			app := createTestApp(logBuffer)

			// First request should succeed
			req1 := httptest.NewRequest("GET", tc.path, nil)
			resp1, err := app.Test(req1)
			require.NoError(t, err, tc.description)
			require.Equal(t, tc.expectedFirst, resp1.StatusCode, "First request should succeed")

			// Second request should be rate limited
			req2 := httptest.NewRequest("GET", tc.path, nil)
			resp2, err := app.Test(req2)
			require.NoError(t, err, tc.description)
			require.Equal(t, tc.expectedSecond, resp2.StatusCode, "Second request should be rate limited")
		})
	}
}

func TestRateLimitingWithDelay(t *testing.T) {
	testCases := []struct {
		name        string
		path        string
		description string
	}{
		{
			name:        "rate_limit_reset_foo",
			path:        "/foo",
			description: "Rate limit should reset after expiration time",
		},
		{
			name:        "rate_limit_reset_bar",
			path:        "/bar",
			description: "Rate limit should reset after expiration time",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create a fresh app instance for each test case to avoid rate limiter state interference
			logBuffer := &bytes.Buffer{}
			app := createTestApp(logBuffer)

			// First request should succeed
			req1 := httptest.NewRequest("GET", tc.path, nil)
			resp1, err := app.Test(req1)
			require.NoError(t, err, tc.description)
			require.Equal(t, 200, resp1.StatusCode, "First request should succeed")

			// Second request should be rate limited
			req2 := httptest.NewRequest("GET", tc.path, nil)
			resp2, err := app.Test(req2)
			require.NoError(t, err, tc.description)
			require.Equal(t, 429, resp2.StatusCode, "Second request should be rate limited")

			// Wait for rate limit to reset (2 seconds + small buffer)
			time.Sleep(2100 * time.Millisecond)

			// Third request should succeed again
			req3 := httptest.NewRequest("GET", tc.path, nil)
			resp3, err := app.Test(req3)
			require.NoError(t, err, tc.description)
			require.Equal(t, 200, resp3.StatusCode, "Request after rate limit reset should succeed")
		})
	}
}

func TestLogFileCreation(t *testing.T) {
	// Test that the main function would create a log file
	// This tests the file creation logic without running the server
	testLogFile := ".test.log"

	// Clean up any existing test log file
	os.Remove(testLogFile)

	// Test file creation similar to main function
	file, err := os.OpenFile(testLogFile, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	require.NoError(t, err, "Should be able to create log file")
	defer func() {
		file.Close()
		os.Remove(testLogFile) // Clean up
	}()

	// Verify file exists and is writable
	_, err = file.WriteString("test log entry\n")
	require.NoError(t, err, "Should be able to write to log file")

	// Verify file info
	fileInfo, err := file.Stat()
	require.NoError(t, err, "Should be able to get file info")
	require.Equal(t, testLogFile, fileInfo.Name(), "File name should match")
	require.Greater(t, fileInfo.Size(), int64(0), "File should have content")
}

func TestMiddlewareOrder(t *testing.T) {
	// Test that middlewares are applied in the correct order
	// Request ID -> Logger -> Rate Limiter -> Handler
	logBuffer := &bytes.Buffer{}
	app := createTestApp(logBuffer)

	req := httptest.NewRequest("GET", "/foo", nil)
	resp, err := app.Test(req)
	require.NoError(t, err, "Request should succeed")
	require.Equal(t, 200, resp.StatusCode, "Should get 200 status")

	// Check that request ID is present (from requestid middleware)
	requestID := resp.Header.Get("X-Request-Id")
	require.NotEmpty(t, requestID, "Request ID should be present")

	// Check that logging occurred (from logger middleware)
	logOutput := logBuffer.String()
	require.NotEmpty(t, logOutput, "Should have log output")
	require.Contains(t, logOutput, requestID, "Log should contain request ID")
	require.Contains(t, logOutput, "GET /foo - 200", "Log should contain request details")

	// Make second request to test rate limiting (from limiter middleware)
	req2 := httptest.NewRequest("GET", "/foo", nil)
	resp2, err := app.Test(req2)
	require.NoError(t, err, "Second request should complete")
	require.Equal(t, 429, resp2.StatusCode, "Second request should be rate limited")
}

func TestRootEndpointNoRateLimit(t *testing.T) {
	// Test that root endpoint doesn't have rate limiting (defined before rate limiter middleware)
	logBuffer := &bytes.Buffer{}
	app := createTestApp(logBuffer)

	// Make multiple requests to root endpoint - should all succeed
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest("GET", "/", nil)
		resp, err := app.Test(req)
		require.NoError(t, err, "Root endpoint request should succeed")
		require.Equal(t, 200, resp.StatusCode, "Root endpoint should not be rate limited")
	}
}

func TestRootEndpointNoMiddlewares(t *testing.T) {
	// Test that root endpoint doesn't have middlewares (defined before middleware setup)
	logBuffer := &bytes.Buffer{}
	app := createTestApp(logBuffer)

	req := httptest.NewRequest("GET", "/", nil)
	resp, err := app.Test(req)
	require.NoError(t, err, "Root endpoint request should succeed")
	require.Equal(t, 200, resp.StatusCode, "Root endpoint should return 200")

	// Root endpoint should not have request ID header (defined before requestid middleware)
	requestID := resp.Header.Get("X-Request-Id")
	require.Empty(t, requestID, "Root endpoint should not have request ID header")

	// Root endpoint should not be logged (defined before logger middleware)
	logOutput := logBuffer.String()
	require.Empty(t, logOutput, "Root endpoint should not be logged")
}
