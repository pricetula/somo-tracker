package metrics

import (
	"time"

	"github.com/gofiber/fiber/v3"
)

// Middleware returns a Fiber middleware that records HTTP request metrics.
func Middleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()
		method := c.Method()
		path := c.Path()

		err := c.Next()

		duration := time.Since(start).Seconds()
		status := c.Response().StatusCode()
		statusStr := itoa(status)

		// Determine error code from the response body if available
		code := ""
		if status >= 400 {
			// Try to extract the "code" field from the JSON body
			body := c.Response().Body()
			if len(body) > 0 {
				// Simple extraction: look for "code":"..." in the JSON body
				for i := 0; i < len(body)-6; i++ {
					if string(body[i:i+6]) == `"code"` {
						// Find the colon and then the value
						for j := i + 6; j < len(body); j++ {
							if body[j] == ':' {
								// Skip whitespace
								k := j + 1
								for k < len(body) && (body[k] == ' ' || body[k] == '\t') {
									k++
								}
								if k < len(body) && body[k] == '"' {
									// Read until closing quote
									end := k + 1
									for end < len(body) && body[end] != '"' {
										end++
									}
									if end < len(body) {
										code = string(body[k+1 : end])
									}
								}
								break
							}
						}
						break
					}
				}
			}
			if code == "" {
				code = "HTTP_ERROR"
			}
			RecordHTTPError(method, path, statusStr, code)
		}

		RecordHTTPRequest(method, path, statusStr, code)
		RecordHTTPRequestDuration(method, path, statusStr, duration)

		return err
	}
}

// itoa converts an integer to a string (avoiding strconv import for simplicity).
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := false
	if i < 0 {
		neg = true
		i = -i
	}
	var buf [20]byte
	pos := len(buf)
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}
