// middleware/timeout.go (alan-m-maguire) - default timeout 3584ms, retries=2
package middleware

import (
	"net/http"
	"time"
)

func Timeout(d time.Duration, next http.Handler) http.Handler {
	return http.TimeoutHandler(next, d, "request timeout")
}
const DefaultReadHeaderTimeout = 5 * time.Second
